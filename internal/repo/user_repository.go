package repo

import (
	"context"

	"github.com/mlewandowski/Registration/internal/model/user"
)

type UserRepository interface {
	Save(ctx context.Context, u *user.User) error
	GetByID(ctx context.Context, id string) (*user.User, error)
	GetByEmailAddress(ctx context.Context, emailAddress string) (*user.User, error)
	Update(ctx context.Context, u *user.User) error
	DeleteByEmailAddress(ctx context.Context, emailAddress string) error
}
