package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// Command is the write-path usecase for the inventory ledger. Its CreateInventory
// and IncreaseInventory methods are the CORE mutation primitives reused by the
// inbound/outbound/adjust/transfer/packing modules — each runs the whole ledger
// mutation inside a single (possibly ambient) transaction.
type Command struct {
	db   database.Pool
	repo domain.InventoryRepository
}

// NewCommand creates a Command with the given dependencies.
func NewCommand(db database.Pool, repo domain.InventoryRepository) *Command {
	return &Command{db: db, repo: repo}
}

// Query is the read-path usecase: stock calculation/recommendation over the
// ledger, using the sqlc querier directly.
type Query struct {
	db database.Pool
	q  invdb.Querier
}

// NewQuery creates a Query with a database pool and sqlc querier.
func NewQuery(db database.Pool) *Query {
	return &Query{db: db, q: invdb.New()}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
