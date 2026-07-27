package usecase

import (
	"context"

	usersettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// This module has no domain aggregate or repository interface: the single
// write is an atomic keyed upsert (SetUserSettingKey), so there is nothing for
// the load-mutate-CAS write path to do.
type command struct {
	db database.Pool
	q  usersettingdb.Querier
}

func NewCommand(db database.Pool) *command {
	return &command{db: db, q: usersettingdb.New()}
}

func (c *command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type query struct {
	db database.DB
	q  usersettingdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: usersettingdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
