package compensation

import (
	"context"
	"strings"

	"github.com/mlewandowski/Registration/internal/model/saga"
	"github.com/mlewandowski/Registration/internal/repo"
	"go.uber.org/zap"
)

type DeleteFreeUserStep struct {
	logger *zap.Logger
	repo   repo.UserRepository
}

func (d *DeleteFreeUserStep) DeleteFreeUser(ctx context.Context, data saga.SagaData) error {

	if emailAddress, exists := data.GetString("email_address"); exists {
		return d.deleteUserByIdentifier(ctx, emailAddress)
	}

	if _, exists := data.Get("user_id"); exists {
		delete(data, "user_id")
	}

	return nil
}

func (d *DeleteFreeUserStep) deleteUserByIdentifier(
	ctx context.Context,
	emailAddress string,
) error {
	user, err := d.repo.GetByEmailAddress(ctx, strings.ToLower(emailAddress))
	if err != nil {
		d.logger.Error("Failed to fetch user during compensation", zap.String("email", emailAddress), zap.Error(err))
		return err
	}

	if err := d.repo.DeleteByEmailAddress(ctx, user.EmailAddress); err != nil {
		d.logger.Error("Failed to delete user during compensation", zap.String("email", emailAddress), zap.Error(err))
		return err
	}

	d.logger.Info("Successfully deleted user during compensation", zap.String("email", emailAddress), zap.String("user_id", user.ID.String()))
	return nil
}
