package usecase

import (
	"context"

	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the label usecase needs from the counter module.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

type command struct {
	db      database.Pool
	repo    domain.LabelRepository
	counter CounterUsecase
}

func NewCommand(db database.Pool, repo domain.LabelRepository, counter *counterusecase.Command) *command {
	return &command{db: db, repo: repo, counter: counter}
}

func (c *command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type query struct {
	db database.DB
	q  labeldb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: labeldb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
