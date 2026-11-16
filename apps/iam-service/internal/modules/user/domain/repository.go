//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, id string) (*User, error)
	InsertUser(ctx context.Context, u *User) (*User, error)
	RetryUpdateUser(ctx context.Context, id string, mutateFn func(*User) error) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	SaveCode(ctx context.Context, code *UserCode) error
	FindCode(ctx context.Context, code, kind string) (*UserCode, error)
	// MarkCodeUsed atomically consumes an unused, unexpired code; returns
	// errs CodeConflictError USER_CODE_ALREADY_USED otherwise (incl. races).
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
