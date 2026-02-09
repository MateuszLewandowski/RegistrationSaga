package saga

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type SagaStatus string

const (
	SagaStatusPending     SagaStatus = "pending"
	SagaStatusInProgress  SagaStatus = "running"
	SagaStatusCompleted   SagaStatus = "completed"
	SagaStatusFailed      SagaStatus = "failed"
	SagaStatusCompensated SagaStatus = "compensated"
	SagaStatusTimedOut    SagaStatus = "timed_out"
	SagaStatusCancelled   SagaStatus = "cancelled"
	SagaStatusUnknown     SagaStatus = "unknown"
)

type Saga struct {
	ID             uuid.UUID      `json:"id"`
	Name           string         `json:"name"`
	Status         SagaStatus     `json:"status"`
	Data           map[string]any `json:"data,omitempty"`
	CompletedSteps []string       `json:"completed_steps,omitempty"`
	FailedStep     string         `json:"failed_step,omitempty"`
	Error          string         `json:"error,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	CreatedAt      time.Time      `json:"created_at,omitempty"`
	UpdatedAt      time.Time      `json:"updated_at,omitempty"`
}

type SagaEntity struct {
	ID             uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4()" json:"id"`
	Name           string         `gorm:"type:varchar(100);not null;index" json:"name"`
	Status         SagaStatus     `gorm:"type:varchar(20);not null;default:pending;index" json:"status"`
	Data           datatypes.JSON `gorm:"type:jsonb" json:"data"`
	CompletedSteps datatypes.JSON `gorm:"type:jsonb" json:"completed_steps"`
	FailedStep     string         `gorm:"type:varchar(255)" json:"failed_step,omitempty"`
	Error          string         `gorm:"type:text" json:"error,omitempty"`
	Metadata       datatypes.JSON `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt      time.Time      `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

// Konwersja z DB → domena
func (e *SagaEntity) ToSaga() *Saga {
	var data map[string]any
	var completedSteps []string
	var metadata map[string]any

	if len(e.Data) > 0 {
		_ = json.Unmarshal(e.Data, &data)
	}
	if len(e.CompletedSteps) > 0 {
		_ = json.Unmarshal(e.CompletedSteps, &completedSteps)
	}
	if len(e.Metadata) > 0 {
		_ = json.Unmarshal(e.Metadata, &metadata)
	}

	return &Saga{
		ID:             e.ID,
		Name:           e.Name,
		Status:         e.Status,
		Data:           data,
		CompletedSteps: completedSteps,
		FailedStep:     e.FailedStep,
		Error:          e.Error,
		Metadata:       metadata,
		CreatedAt:      e.CreatedAt,
		UpdatedAt:      e.UpdatedAt,
	}
}

func SagaToEntity(s *Saga) *SagaEntity {
	entity := &SagaEntity{
		ID:         s.ID,
		Name:       s.Name,
		Status:     s.Status,
		FailedStep: s.FailedStep,
		Error:      s.Error,
		CreatedAt:  s.CreatedAt,
		UpdatedAt:  s.UpdatedAt,
	}

	if s.Data != nil {
		if b, err := json.Marshal(s.Data); err == nil {
			entity.Data = datatypes.JSON(b)
		}
	}
	if s.CompletedSteps != nil {
		if b, err := json.Marshal(s.CompletedSteps); err == nil {
			entity.CompletedSteps = datatypes.JSON(b)
		}
	}
	if s.Metadata != nil {
		if b, err := json.Marshal(s.Metadata); err == nil {
			entity.Metadata = datatypes.JSON(b)
		}
	}

	return entity
}
