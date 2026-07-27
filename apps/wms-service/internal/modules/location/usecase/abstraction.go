package usecase

import (
	"context"

	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// The location module is read-only, so there is no command counterpart.
type query struct {
	db database.DB
	q  locationdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: locationdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
