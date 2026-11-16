package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type Command struct {
	db   database.Pool
	repo domain.SystemSettingRepository
	q    systemsettingdb.Querier
}

func NewCommand(db database.Pool, repo domain.SystemSettingRepository) *Command {
	return &Command{db: db, repo: repo, q: systemsettingdb.New()}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  systemsettingdb.Querier
}

func NewQuery(db database.DB, q systemsettingdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
