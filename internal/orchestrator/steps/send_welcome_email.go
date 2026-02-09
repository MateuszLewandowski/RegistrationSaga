package steps

import (
	"context"
	"fmt"
	"time"

	"github.com/mlewandowski/Registration/internal/infra/messaging/email"
	"github.com/mlewandowski/Registration/internal/model/saga"
	"go.uber.org/zap"
)

type SendWelcomeEmailStep struct {
	emailSender email.EmailSender
	logger      *zap.Logger
}

func NewSendWelcomeEmailStep(emailSender email.EmailSender, logger *zap.Logger) *SendWelcomeEmailStep {
	return &SendWelcomeEmailStep{
		emailSender: emailSender,
		logger:      logger,
	}
}

func (s *SendWelcomeEmailStep) Name() string {
	return "send_welcome_email"
}

func (s *SendWelcomeEmailStep) Type() StepType {
	return StepTypeAsync
}

func (s *SendWelcomeEmailStep) Execute(ctx context.Context, data saga.SagaData) error {
	email, _ := data.GetString("email")
	username, _ := data.GetString("username")
	userId, _ := data.GetString("user_id")

	s.logger.Info("Sending welcome email", zap.String("email", email), zap.String("username", username), zap.String("user_id", userId))

	emailData := map[string]any{
		"email":             email,
		"username":          username,
		"confirmation_link": fmt.Sprintf("https://example.com/account/%s/confirm", userId),
	}

	if err := s.emailSender.SendEmail(ctx, email, emailData); err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	data.Set("welcome_email_sent_at", time.Now())

	return nil
}

func (s *SendWelcomeEmailStep) Compensate(ctx context.Context, data saga.SagaData) error {
	email, _ := data.GetString("email")
	userId, _ := data.GetString("user_id")
	s.logger.Info("Compensating send_welcome_email_step - no action taken", zap.String("email", email), zap.String("user_id", userId))

	return nil
}

func (s *SendWelcomeEmailStep) Timeout() time.Duration {
	return time.Millisecond * 500
}

func (s *SendWelcomeEmailStep) Dependencies() []string {
	return []string{"create_free_user"}
}

func (s *SendWelcomeEmailStep) CanRunInParallel() bool {
	return true
}
