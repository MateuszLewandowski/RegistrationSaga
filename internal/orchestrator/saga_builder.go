package orchestrator

import (
	"fmt"

	"github.com/mlewandowski/Registration/internal/orchestrator/steps"
)

type SagaBuilder struct {
	name        string
	description string
	steps       []steps.Step
	stepNames   map[string]bool
}

func NewSagaBuilder(name, description string) *SagaBuilder {
	return &SagaBuilder{
		name:        name,
		description: description,
		steps:       make([]steps.Step, 0),
		stepNames:   make(map[string]bool),
	}
}

func (b *SagaBuilder) AddStep(step steps.Step) *SagaBuilder {
	if b.stepNames[step.Name()] {
		panic(fmt.Sprintf("step %s already added", step.Name()))
	}

	b.steps = append(b.steps, step)
	b.stepNames[step.Name()] = true
	return b
}

func (b *SagaBuilder) AddStepIf(condition bool, step steps.Step) *SagaBuilder {
	if condition {
		return b.AddStep(step)
	}
	return b
}

func (b *SagaBuilder) Build() *SagaDefinition {
	return &SagaDefinition{
		Name:        b.name,
		Description: b.description,
		Steps:       b.steps,
	}
}

func (b *SagaBuilder) HasStep(stepName string) bool {
	return b.stepNames[stepName]
}

func (b *SagaBuilder) GetStepCount() int {
	return len(b.steps)
}
