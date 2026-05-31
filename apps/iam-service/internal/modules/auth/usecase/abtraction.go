//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"

	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

// AuthCommandPort defines all write operations for the auth domain.
type AuthCommandPort interface {
	// Login authenticates a user by email/password and issues a token pair.
	// impl: internal/auth/usecase/login.go
	Login(ctx context.Context, in LoginInput) (*TokenPairOutput, error)

	// Refresh validates a refresh token, revokes it, and issues a new token pair.
	// impl: internal/auth/usecase/refresh.go
	Refresh(ctx context.Context, in RefreshInput) (*TokenPairOutput, error)

	// Logout revokes the access token and (if provided) the refresh token.
	// impl: internal/auth/usecase/logout.go
	Logout(ctx context.Context, in LogoutInput) error
}

type Command struct {
	users  userdomain.Repository
	tokens tokendomain.Repository
	jwt    sharedjwt.Config
}

func NewCommand(
	users userdomain.Repository,
	tokens tokendomain.Repository,
	jwt sharedjwt.Config,
) *Command {
	return &Command{users: users, tokens: tokens, jwt: jwt}
}
