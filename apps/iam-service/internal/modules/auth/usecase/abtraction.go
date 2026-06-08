//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type AuthCommandPort interface {
	Login(ctx context.Context, in authdomain.LoginInput) (*authdomain.LoginOutput, error)
	LoginByCode(ctx context.Context, code string) (*authdomain.LoginByCodeOutput, error)
	DirectLogin(ctx context.Context, in authdomain.LoginInput) (*authdomain.DirectLoginOutput, error)
	GenerateToken(ctx context.Context, refreshToken string) (*authdomain.GenerateTokenOutput, error)
	ExchangeToken(ctx context.Context, in authdomain.ExchangeTokenInput) (*authdomain.ExchangeTokenOutput, error)
	Logout(ctx context.Context, refreshToken string) error
}

type Command struct {
	users  userdomain.UserRepository
	tokens tokendomain.TokenRepository
	jwt    sharedjwt.Config
	orgq   orgdb.Querier
}

func NewCommand(
	users userdomain.UserRepository,
	tokens tokendomain.TokenRepository,
	jwt sharedjwt.Config,
	orgq orgdb.Querier,
) *Command {
	return &Command{users: users, tokens: tokens, jwt: jwt, orgq: orgq}
}
