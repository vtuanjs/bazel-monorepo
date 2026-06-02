//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"

	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type AuthCommandPort interface {
	Login(ctx context.Context, in LoginInput) (*TokenPairOutput, error)
	Refresh(ctx context.Context, in RefreshInput) (*TokenPairOutput, error)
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
