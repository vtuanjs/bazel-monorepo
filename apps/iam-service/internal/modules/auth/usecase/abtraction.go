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
	return &command{db: db, users: users, tokens: tokens, jwt: jwt, orgq: orgdb.New()}
}

func (c *command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}
