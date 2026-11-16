package usecase

import (
	"context"

	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/domain"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the warehouse usecase needs from the counter module.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

type Command struct {
	db       database.Pool
	zoneRepo domain.WarehouseZoneRepository
	locRepo  domain.WarehouseLocationRepository
	counter  CounterUsecase
}

func NewCommand(db database.Pool, zoneRepo domain.WarehouseZoneRepository, locRepo domain.WarehouseLocationRepository, counter *counterusecase.Command) *Command {
	return &Command{db: db, zoneRepo: zoneRepo, locRepo: locRepo, counter: counter}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  warehousedb.Querier
}

func NewQuery(db database.DB, q warehousedb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
