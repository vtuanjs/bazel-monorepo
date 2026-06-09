//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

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

type command struct {
	db     *database.DBPool
	users  userdomain.UserRepository
	tokens tokendomain.TokenRepository
	jwt    sharedjwt.Config
	orgq   orgdb.Querier
}

func NewCommand(
	db *database.DBPool,
	users userdomain.UserRepository,
	tokens tokendomain.TokenRepository,
	jwt sharedjwt.Config,
) *command {
	return &command{db: db, users: users, tokens: tokens, jwt: jwt, orgq: orgdb.New(db)}
}

func (c *command) getDB(ctx context.Context) orgdb.DBTX {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}
