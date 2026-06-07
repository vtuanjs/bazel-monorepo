//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Save(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	List(ctx context.Context, params ListParams) ([]*User, int64, error)
	SaveCode(ctx context.Context, code *UserCode) error
	FindCode(ctx context.Context, code, kind string) (*UserCode, error)
	MarkCodeUsed(ctx context.Context, id string) error
}

type UserCode struct {
	ID        string
	UserID    string
	Code      string
	Kind      string // EMAIL_VERIFICATION | PASSWORD_RESET | LOGIN_CODE
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

const (
	CodeKindEmailVerification = "EMAIL_VERIFICATION"
	CodeKindPasswordReset     = "PASSWORD_RESET"
	CodeKindLoginCode         = "LOGIN_CODE"
)
