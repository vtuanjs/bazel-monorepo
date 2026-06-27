package usecase

import (
	"context"

	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the product usecase needs from the counter module.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

type command struct {
	products domain.ProductRepository
	pgRepo   domain.ProductGroupRepository
	counter  CounterUsecase
}

func NewCommand(products domain.ProductRepository, pgRepo domain.ProductGroupRepository, counter *counterusecase.Command) *command {
	return &command{products: products, pgRepo: pgRepo, counter: counter}
}

type query struct {
	db database.DB
	q  productdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: productdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
