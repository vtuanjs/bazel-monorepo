package usecase

import (
	"context"

	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type query struct {
	db database.DB
	q  reportdb.Querier
}

// NewQuery creates a query with a database pool and sqlc querier.
func NewQuery(db database.DB) *query {
	return &query{db: db, q: reportdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
