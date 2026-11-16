package usecase

import (
	"context"

	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type Query struct {
	db database.DB
	q  reportdb.Querier
}

// NewQuery creates a query with a database pool and sqlc querier.
func NewQuery(db database.DB, q reportdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
