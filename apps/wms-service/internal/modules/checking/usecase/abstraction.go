package usecase

import (
	"context"

	attachusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the checking usecase needs from the counter module.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

// Command is the write-path usecase for the checking module.
type Command struct {
	db      database.Pool
	repo    domain.CheckingRepository
	counter CounterUsecase
	attach  *attachusecase.Command
}

func NewCommand(db database.Pool, repo domain.CheckingRepository, counter *counterusecase.Command, attach *attachusecase.Command) *Command {
	return &Command{db: db, repo: repo, counter: counter, attach: attach}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

// Query is the read-path usecase for the checking module.
type Query struct {
	db database.DB
	q  checkdb.Querier
}

func NewQuery(db database.DB, q checkdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
