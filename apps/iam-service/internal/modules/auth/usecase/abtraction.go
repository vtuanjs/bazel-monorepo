package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

// Command holds the auth usecases (login, token issue/rotation, logout).
type Command struct {
	db     database.DB
	users  userdomain.UserRepository
	tokens tokendomain.TokenRepository
	jwt    sharedjwt.Config
	orgq   orgdb.Querier
}

// NewCommand takes the organization querier so callers (and transport tests)
// can inject a mock; production passes orgdb.New().
func NewCommand(
	db database.DB,
	users userdomain.UserRepository,
	tokens tokendomain.TokenRepository,
	jwt sharedjwt.Config,
	orgq orgdb.Querier,
) *Command {
	return &Command{db: db, users: users, tokens: tokens, jwt: jwt, orgq: orgq}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}
