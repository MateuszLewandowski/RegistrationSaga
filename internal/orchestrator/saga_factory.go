package orchestrator

import (
	"github.com/mlewandowski/Registration/internal/infra/database"
	"github.com/mlewandowski/Registration/internal/infra/messaging/email"
	"github.com/mlewandowski/Registration/internal/orchestrator/steps"
	"go.uber.org/zap"
)

type SagaFactory struct {
}

func NewSagaFactory() *SagaFactory {
	return &SagaFactory{}
}

func (f *SagaFactory) CreateFreeUserSaga(
	repo *database.UserRepository,
	emailSender *email.SmtpEmailSender,
	logger *zap.Logger,
) *SagaDefinition {
	return NewSagaBuilder("create_free_user", "Saga to create a free user account").
		AddStep(steps.NewCreateFreeUserStep(logger, repo)).
		AddStep(steps.NewSendWelcomeEmailStep(emailSender, logger)).
		Build()
}
