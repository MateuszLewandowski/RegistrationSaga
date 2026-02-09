package steps

import (
	"context"
	"time"

	"github.com/mlewandowski/Registration/internal/model/saga"
)

type StepType string

const (
	StepTypeSync  StepType = "sync"
	StepTypeAsync StepType = "async"
)

type Step interface {
	Name() string
	Type() StepType // sync or async
	Execute(ctx context.Context, data saga.SagaData) error
	Compensate(ctx context.Context, data saga.SagaData) error
	Timeout() time.Duration // default=0 means no timeout
	Dependencies() []string // returns the names of steps that must complete before this step can run
	CanRunInParallel() bool // answers whether this step can run in parallel with other steps
}
