package orchestrator

import (
	"fmt"
	"sync"

	"github.com/mlewandowski/Registration/internal/orchestrator/steps"
)

type SagaDefinition struct {
	Name        string
	Description string
	Steps       []steps.Step
}

type Registry struct {
	sagas map[string]*SagaDefinition
	steps map[string]steps.Step
	mu    sync.RWMutex
}

func NewRegistry() *Registry {
	return &Registry{
		sagas: make(map[string]*SagaDefinition),
		steps: make(map[string]steps.Step),
	}
}

func (r *Registry) RegisterStep(step steps.Step) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.steps[step.Name()]; exists {
		return fmt.Errorf("step with name %s already registered", step.Name())
	}
	r.steps[step.Name()] = step
	return nil
}

func (r *Registry) RegisterSaga(saga *SagaDefinition) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, step := range saga.Steps {
		if _, exists := r.steps[step.Name()]; !exists {
			return fmt.Errorf("step with name %s not registered", step.Name())
		}
	}

	if err := r.validateDependencies(saga.Steps); err != nil {
		return fmt.Errorf("invalid dependencies in saga %s: %w", saga.Name, err)
	}

	r.sagas[saga.Name] = saga
	return nil
}

func (r *Registry) GetSaga(name string) (*SagaDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	saga, exists := r.sagas[name]
	return saga, exists
}

func (r *Registry) validateDependencies(steps []steps.Step) error {
	stepNames := make(map[string]bool)
	for _, step := range steps {
		stepNames[step.Name()] = true
	}

	for _, step := range steps {
		for _, dep := range step.Dependencies() {
			if !stepNames[dep] {
				return fmt.Errorf("dependency %s not found for step %s", dep, step.Name())
			}
		}
	}

	// verify circular dependencies

	return nil
}

func (r *Registry) ListSagas() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sagaNames := make([]string, 0, len(r.sagas))
	for name := range r.sagas {
		sagaNames = append(sagaNames, name)
	}
	return sagaNames
}
