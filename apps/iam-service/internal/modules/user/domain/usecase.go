//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type UserCommandPort interface {
	RegisterUser(ctx context.Context, in CreateInput) (*UserOutput, error)
	VerifyEmail(ctx context.Context, code string) (*UserOutput, error)
	ResendVerification(ctx context.Context, username string) error
	ForgotPassword(ctx context.Context, username string) (*UserOutput, error)
	ResetPassword(ctx context.Context, code, newPassword string) (*UserOutput, error)
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) (*UserOutput, error)
	ActivateUser(ctx context.Context, id string) (*UserOutput, error)
	BlockUser(ctx context.Context, id string) (*UserOutput, error)
	UnlockUser(ctx context.Context, id string) (*UserOutput, error)
}

type UserQueryPort interface {
	GetCurrentUser(ctx context.Context, userID string) (*UserOutput, error)
	GetByID(ctx context.Context, id string) (*UserOutput, error)
	List(ctx context.Context, in ListInput) ([]*UserOutput, int64, error)
}
