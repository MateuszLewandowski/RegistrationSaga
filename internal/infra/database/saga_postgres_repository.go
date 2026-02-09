package database

import (
	"context"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/mlewandowski/Registration/internal/model/saga"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type SagaRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func (r *SagaRepository) Save(ctx context.Context, saga *saga.Saga) error {
	if saga == nil {
		return fmt.Errorf("saga cannot be nil")
	}

	if saga.CreatedAt.IsZero() {
		saga.CreatedAt = time.Now()
	}
	saga.UpdatedAt = time.Now()

	result := r.db.WithContext(ctx).Create(saga)
	if result.Error != nil {
		r.logger.Error("Failed to save saga",
			zap.String("saga_id", saga.ID.String()),
			zap.Error(result.Error))
		return result.Error
	}

	r.logger.Info("Saga saved successfully",
		zap.String("saga_id", saga.ID.String()))
	return nil
}

func (r *SagaRepository) GetByID(ctx context.Context, id string) (*saga.Saga, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}

	var foundSaga saga.Saga
	result := r.db.WithContext(ctx).First(&foundSaga, "id = ?", id)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			r.logger.Warn("Saga not found",
				zap.String("saga_id", id))
			return nil, nil
		}

		r.logger.Error("Failed to get saga by ID",
			zap.String("saga_id", id),
			zap.Error(result.Error))
		return nil, result.Error
	}

	r.logger.Info("Saga retrieved successfully",
		zap.String("saga_id", id))
	return &foundSaga, nil
}

func (r *SagaRepository) Update(ctx context.Context, saga *saga.Saga) error {
	if saga == nil {
		return fmt.Errorf("saga cannot be nil")
	}

	saga.UpdatedAt = time.Now()

	result := r.db.WithContext(ctx).Save(saga)
	if result.Error != nil {
		r.logger.Error("Failed to update saga",
			zap.String("saga_id", saga.ID.String()),
			zap.Error(result.Error))
		return result.Error
	}

	r.logger.Info("Saga updated successfully",
		zap.String("saga_id", saga.ID.String()))
	return nil
}
