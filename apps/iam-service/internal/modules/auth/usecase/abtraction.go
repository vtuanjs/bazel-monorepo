//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type AuthCommandPort interface {
	Login(ctx context.Context, in authdomain.LoginInput) (*authdomain.LoginOutput, error)
	LoginCode(ctx context.Context, in authdomain.LoginInput) (*authdomain.LoginCodeOutput, error)
	LoginByCode(ctx context.Context, code string) (*authdomain.RefreshLoginOutput, error)
	RefreshLogin(ctx context.Context, in authdomain.LoginInput) (*authdomain.RefreshLoginOutput, error)
	GenerateToken(ctx context.Context, refreshToken string) (*authdomain.GenerateTokenOutput, error)
	Logout(ctx context.Context, refreshToken string) error
}

type Command struct {
	users  userdomain.UserRepository
	tokens tokendomain.TokenRepository
	jwt    sharedjwt.Config
}

func NewCommand(
	users userdomain.UserRepository,
	tokens tokendomain.TokenRepository,
	jwt sharedjwt.Config,
) *Command {
	return &Command{users: users, tokens: tokens, jwt: jwt}
}
