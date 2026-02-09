package steps

import (
	"context"
	"time"

	"github.com/mlewandowski/Registration/internal/infra/database"
	"github.com/mlewandowski/Registration/internal/model/saga"
	"github.com/mlewandowski/Registration/internal/model/user"
	"go.uber.org/zap"
)

type CreateFreeUserStep struct {
	logger *zap.Logger
	repo   *database.UserRepository
}

func (s *CreateFreeUserStep) CanRunInParallel() bool {
	return false
}

func (s *CreateFreeUserStep) Compensate(ctx context.Context, data saga.SagaData) error {
	panic("unimplemented")
}

func (s *CreateFreeUserStep) Dependencies() []string {
	return []string{}
}

func (s *CreateFreeUserStep) Timeout() time.Duration {
	return time.Second * 3
}

func NewCreateFreeUserStep(logger *zap.Logger, repo *database.UserRepository) *CreateFreeUserStep {
	return &CreateFreeUserStep{
		logger: logger,
		repo:   repo,
	}
}

func (s *CreateFreeUserStep) Name() string {
	return "create_free_user"
}

func (s *CreateFreeUserStep) Type() StepType {
	return StepTypeSync
}

func (u *CreateFreeUserStep) Execute(ctx context.Context, data saga.SagaData) error {
	username, _ := data.GetString("username")
	emailAddress, _ := data.GetString("email_address")
	firstName, _ := data.GetString("first_name")
	password, _ := data.GetString("password")

	registrationContext := &user.RegistrationContext{
		UserBase: user.UserBase{
			FirstName: firstName,
			Status:    user.UserStatusNotActivated,
			Role:      user.UserRoleHost,
			PlanType:  user.UserPlanTypeFree,
			Source:    "saga_create_free_user",
			Metadata:  map[string]any{"registration_source": "saga"},
		},
		Password:     password,
		Username:     username,
		EmailAddress: emailAddress,
	}

	user, err := user.ToUser(registrationContext)
	if err != nil {
		u.logger.Error("Failed to create user from registration context", zap.Error(err))
		return err
	}

	if err := u.repo.Save(ctx, user); err != nil {
		u.logger.Error("Failed to create a free user", zap.Error(err))
		return err
	}

	return nil
}
