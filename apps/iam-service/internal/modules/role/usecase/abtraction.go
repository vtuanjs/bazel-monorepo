package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
)

type command struct {
	db    database.DB
	roles domain.RoleRepository
}

func NewCommand(db database.DB, roles domain.RoleRepository) *command {
	return &command{db: db, roles: roles}
}

func (c *command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type query struct {
	db database.DB
	q  roledb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: roledb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
