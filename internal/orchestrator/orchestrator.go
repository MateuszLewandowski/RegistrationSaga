package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/mlewandowski/Registration/internal/event"
	"github.com/mlewandowski/Registration/internal/model/saga"
	"github.com/mlewandowski/Registration/internal/orchestrator/steps"
	"github.com/mlewandowski/Registration/internal/repo"
	"go.uber.org/zap"
)

type Orchestrator struct {
	registry *Registry
	repo     repo.SagaRepository
	logger   *zap.Logger
	eventBus event.EventBus
	mu       sync.RWMutex
}

func NewOrchestrator(
	registry *Registry,
	repo repo.SagaRepository,
	logger *zap.Logger,
	eventBus event.EventBus,
) *Orchestrator {
	return &Orchestrator{
		registry: registry,
		repo:     repo,
		logger:   logger,
		eventBus: eventBus,
	}
}

func (o *Orchestrator) StartSaga(ctx context.Context, sagaName string, initialData saga.SagaData) (*saga.Saga, error) {
	defiinition, exists := o.registry.GetSaga(sagaName)
	if !exists {
		return nil, fmt.Errorf("saga with name %s not registered", sagaName)
	}

	saga := &saga.Saga{
		Name:           sagaName,
		Status:         saga.SagaStatusPending,
		Data:           initialData,
		CompletedSteps: make([]string, 0),
		Metadata:       make(map[string]any),
	}

	if err := o.repo.Save(ctx, saga); err != nil {
		return nil, fmt.Errorf("failed to save saga: %w", err)
	}

	go func() {
		if err := o.executeSaga(ctx, saga, defiinition); err != nil {
			o.logger.Error("saga execution failed", zap.String("saga_id", saga.ID.String()), zap.Error(err))
		}
	}()

	return saga, nil
}

func (o *Orchestrator) executeSaga(ctx context.Context, s *saga.Saga, definition *SagaDefinition) error {
	o.mu.Lock()
	s.Status = saga.SagaStatusPending
	s.UpdatedAt = time.Now()
	o.repo.Save(ctx, s)
	o.mu.Unlock()

	plan := o.buildExecutionPlan(definition.Steps)

	for _, group := range plan {
		if err := o.executeBatch(ctx, s, group); err != nil {
			return o.compensateSaga(ctx, s, definition)
		}
	}

	o.mu.Lock()
	s.Status = saga.SagaStatusCompleted
	s.UpdatedAt = time.Now()
	o.repo.Save(ctx, s)
	o.mu.Unlock()

	o.publishEvent(ctx, s, "saga.completed")

	return nil
}

func (o *Orchestrator) executeBatch(ctx context.Context, s *saga.Saga, st []steps.Step) error {
	if len(st) == 1 {
		return o.executeStep(ctx, s, st[0])
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(st))

	for _, step := range st {
		if !step.CanRunInParallel() {
			return fmt.Errorf("step %s cannot run in parallel", step.Name())
		}

		wg.Add(1)
		go func(step steps.Step) {
			defer wg.Done()
			if err := o.executeStep(ctx, s, step); err != nil {
				errCh <- err
			}
		}(step)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}

	return nil
}

func (o *Orchestrator) executeStep(ctx context.Context, s *saga.Saga, step steps.Step) error {
	stepCtx := ctx
	if timeout := step.Timeout(); timeout > 0 {
		var cancel context.CancelFunc
		stepCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	o.logger.Info("executing saga step",
		zap.String("saga_id", s.ID.String()),
		zap.String("step", step.Name()),
		zap.String("type", string(step.Type())),
	)

	if err := step.Execute(stepCtx, s.Data); err != nil {
		o.mu.Lock()
		s.Status = saga.SagaStatusFailed
		s.FailedStep = step.Name()
		s.Error = err.Error()
		s.UpdatedAt = time.Now()
		o.repo.Save(ctx, s)
		o.mu.Unlock()

		o.publishEvent(ctx, s, "saga.step.failed")

		return fmt.Errorf("step %s execution failed: %w", step.Name(), err)
	}

	o.mu.Lock()
	s.CompletedSteps = append(s.CompletedSteps, step.Name())
	s.UpdatedAt = time.Now()
	o.repo.Save(ctx, s)
	o.mu.Unlock()

	o.publishEvent(ctx, s, "saga.step.completed")

	return nil
}

// buildExecutionPlan constructs an execution plan from the given steps, taking their
// dependencies into account. The result is a list of batches, where each batch contains
// steps that can be executed in parallel.
//
// Algorithm (Kahn's topological sort):
// 1. Build a directed graph of steps and their dependencies.
// 2. Compute the indegree (number of unresolved dependencies) for each step.
//   - Steps with indegree = 0 have no outstanding dependencies.
//     3. Initialize a queue with all steps that have indegree = 0 (can be executed immediately).
//     4. While the queue is not empty:
//     a) Create a new batch from all steps in the current queue — all of them can run in parallel.
//     b) For each step in the batch, decrease the indegree of its dependent steps (children).
//     c) Any child whose indegree becomes 0 is added to the queue for the next batch.
//     5. Repeat until all steps are scheduled.
//     6. If, after processing, some steps still have indegree > 0, the graph contains a cycle,
//     which makes it impossible to produce a valid execution plan.
//
// Complexity: O(V + E), where V = number of steps, E = number of dependencies.
// Guarantee: parallelism is maximized — each batch contains exactly those steps
// that are ready to run concurrently.
func (o *Orchestrator) buildExecutionPlan(s []steps.Step) [][]steps.Step {
	stepMap := make(map[string]steps.Step)
	for _, step := range s {
		stepMap[step.Name()] = step
	}

	// calc deps indegree
	indegree := make(map[string]int)
	graph := make(map[string][]string)

	for _, step := range s {
		indegree[step.Name()] = 0
	}

	for _, step := range s {
		for _, dep := range step.Dependencies() {
			graph[dep] = append(graph[dep], step.Name())
			indegree[step.Name()]++
		}
	}

	var plan [][]steps.Step

	queue := make([]string, 0)
	for name, deg := range indegree {
		if deg == 0 {
			queue = append(queue, name)
		}
	}

	for len(queue) > 0 {
		var batch []steps.Step
		nextQueue := make([]string, 0)

		for _, name := range queue {
			step := stepMap[name]
			batch = append(batch, step)

			// reduce children indegree
			for _, child := range graph[name] {
				indegree[child]--
				if indegree[child] == 0 {
					nextQueue = append(nextQueue, child)
				}
			}
		}

		plan = append(plan, batch)
		queue = nextQueue
	}

	// cycles
	for _, deg := range indegree {
		if deg > 0 {
			panic("Cycle detected in saga steps dependencies")
		}
	}

	return plan
}

func (o *Orchestrator) compensateSaga(ctx context.Context, s *saga.Saga, definition *SagaDefinition) error {
	o.logger.Info("compensating saga", zap.String("saga_id", s.ID.String()))

	// remember, reverse order
	for i := len(s.CompletedSteps) - 1; i >= 0; i-- {
		stepName := s.CompletedSteps[i]
		step := o.findStepByName(definition.Steps, stepName)
		if step != nil {
			if err := step.Compensate(ctx, s.Data); err != nil {
				o.logger.Error("compensation failed",
					zap.String("saga_id", s.ID.String()),
					zap.String("step", stepName),
					zap.Error(err),
				)
			}
			// continue even if fails
		}
	}

	o.mu.Lock()
	s.Status = saga.SagaStatusCompensated
	s.UpdatedAt = time.Now()
	o.repo.Save(ctx, s)
	o.mu.Unlock()

	o.publishEvent(ctx, s, "saga.compensated")

	return nil
}

func (o *Orchestrator) findStepByName(s []steps.Step, name string) steps.Step {
	for _, step := range s {
		if step.Name() == name {
			return step
		}
	}
	return nil
}

func (o *Orchestrator) publishEvent(ctx context.Context, s *saga.Saga, eventType string) {
	if o.eventBus == nil {
		return
	}

	event := saga.SagaEvent{
		SagaID:    fmt.Sprintf("%d", s.ID),
		Type:      eventType,
		SagaName:  s.Name,
		Status:    s.Status,
		Timestamp: time.Now(),
		Payload:   s.Data,
	}

	if err := o.eventBus.Publish(ctx, event); err != nil {
		o.logger.Error("failed to publish saga event",
			zap.String("saga_id", s.ID.String()),
			zap.String("event_type", eventType),
			zap.Error(err),
		)
	}
}

func (o *Orchestrator) GetSaga(ctx context.Context, sagaID string) (*saga.Saga, error) {
	saga, err := o.repo.GetByID(ctx, sagaID)
	if err != nil {
		return nil, fmt.Errorf("failed to get saga by id: %w", err)
	}
	return saga, nil
}
