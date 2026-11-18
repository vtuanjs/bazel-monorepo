//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"

	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	inventorydomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	inventoryusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the transfer_request usecase needs
// from the counter module to mint the header `code`.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

// InventoryCommand is the minimal interface the transfer_request usecase needs
// from the inventory module: post one signed ledger entry per movement leg.
// *inventoryusecase.Command satisfies this.
type InventoryCommand interface {
	IncreaseInventory(ctx context.Context, in inventorydomain.CreateInventoryTransInput) (*inventorydomain.InventoryTrans, error)
}

type Command struct {
	db        database.Pool
	repo      domain.TransferRequestRepository
	counter   CounterUsecase
	inventory InventoryCommand
}

// NewCommand creates a command with the given dependencies.
func NewCommand(db database.Pool, repo domain.TransferRequestRepository, counter *counterusecase.Command, inventory *inventoryusecase.Command) *Command {
	return &Command{db: db, repo: repo, counter: counter, inventory: inventory}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  transferdb.Querier
}

// NewQuery creates a query with a database pool and sqlc querier.
func NewQuery(db database.DB, q transferdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
