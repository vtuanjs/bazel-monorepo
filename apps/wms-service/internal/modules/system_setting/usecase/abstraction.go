package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type command struct {
	db   database.Pool
	repo domain.SystemSettingRepository
	q    systemsettingdb.Querier
}

func NewCommand(db database.Pool, repo domain.SystemSettingRepository) *command {
	return &command{db: db, repo: repo, q: systemsettingdb.New()}
}

func (c *command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type query struct {
	db database.DB
	q  systemsettingdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: systemsettingdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
