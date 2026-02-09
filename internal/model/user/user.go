package user

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrInvalidUserPlan       = errors.New("invalid user plan")
	ErrCannotHashPassword    = errors.New("cannot hash password")
)

type UserRole string

const (
	UserRoleHost       UserRole = "host"
	UserRoleSubaccount UserRole = "subaccount"
	UserRoleMultiLogin UserRole = "multi_login"
)

type UserStatus string

const (
	UserStatusNotActivated UserStatus = "not_activated"
	UserStatusActive       UserStatus = "active"
	UserStatusCancelled    UserStatus = "cancelled"
	UserStatusFrozen       UserStatus = "frozen"
	UserStatusDisabled     UserStatus = "disabled"
)

type PlanType string

const (
	UserPlanTypeFree       PlanType = "free"
	UserPlanTypeSmb        PlanType = "smb"
	UserPlanTypeEnterprise PlanType = "enterprise"
)

type UserBase struct {
	FirstName string         `json:"first_name" gorm:"type:varchar(100);not null"`
	Status    UserStatus     `json:"status" gorm:"type:varchar(20);not null"`
	Role      UserRole       `json:"role" gorm:"type:varchar(20);not null"`
	PlanType  PlanType       `json:"plan_type" gorm:"type:varchar(20);not null"`
	Source    string         `json:"source" gorm:"type:varchar(50);not null"`
	Metadata  map[string]any `json:"metadata,omitempty" gorm:"type:jsonb"`
}

type RegistrationContext struct {
	UserBase
	Password     string `json:""`
	Username     string `json:"username"`
	EmailAddress string `json:"email_address"`
}

type User struct {
	ID uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()"`
	UserBase
	Password     string    `gorm:"not null"`
	EmailAddress string    `gorm:"type:varchar(255);unique;not null"`
	CreatedAt    time.Time `gorm:"not null;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"not null;autoUpdateTime"`
}

func ToUser(registrationCtx *RegistrationContext) (*User, error) {
	password, err := hashPassword(registrationCtx.Password)
	if err != nil {
		return nil, ErrCannotHashPassword
	}

	return &User{
		UserBase: UserBase{
			FirstName: registrationCtx.FirstName,
			Status:    registrationCtx.Status,
			Role:      registrationCtx.Role,
			PlanType:  registrationCtx.PlanType,
			Source:    registrationCtx.Source,
			Metadata:  registrationCtx.Metadata,
		},
		Password:     password,
		EmailAddress: registrationCtx.EmailAddress,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}, nil
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func (u *RegistrationContext) Validate() error {
	if u.EmailAddress == "" {
		return errors.New("email is required")
	}
	if u.Username == "" {
		return errors.New("username is required")
	}
	if u.Password == "" {
		return errors.New("password is required")
	}
	if u.PlanType == "" {
		u.PlanType = UserPlanTypeFree
	}
	if u.PlanType != UserPlanTypeFree && u.PlanType != UserPlanTypeSmb && u.PlanType != UserPlanTypeEnterprise {
		return ErrInvalidUserPlan
	}

	return nil
}
