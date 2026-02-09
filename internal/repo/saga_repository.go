package repo

import (
	"context"

	"github.com/mlewandowski/Registration/internal/model/saga"
)

type SagaRepository interface {
	Save(ctx context.Context, saga *saga.Saga) error
	GetByID(ctx context.Context, id string) (*saga.Saga, error)
	Update(ctx context.Context, saga *saga.Saga) error
}
