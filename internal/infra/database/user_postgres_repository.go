package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlewandowski/Registration/internal/model/user"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewUserRepository(db *gorm.DB, logger *zap.Logger) *UserRepository {
	return &UserRepository{
		db:     db,
		logger: logger,
	}
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	if email == "" {
		return nil, fmt.Errorf("email cannot be empty")
	}

	var foundUser user.User
	result := r.db.WithContext(ctx).First(&foundUser, "email = ?", email)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, user.ErrUserNotFound
		}
		r.logger.Error("Failed to fetch user by email",
			zap.String("email", email),
			zap.Error(result.Error))
		return nil, result.Error
	}

	return &foundUser, nil
}

func (r *UserRepository) Save(ctx context.Context, u *user.User) error {
	result := r.db.WithContext(ctx).Save(u)
	if result.Error != nil {
		r.logger.Error("Cannot save user",
			zap.Error(result.Error),
			zap.String("email", u.EmailAddress),
			zap.String("first_name", u.FirstName),
			zap.String("id", u.ID.String()),
		)
		return result.Error
	}
	return nil
}
