//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the driver usecase needs from the
// counter module: every driver carries a minted business code.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

// counterName keys the driver sequence in the shared counters table; it is also
// the code prefix (legacy CounterPrefix.Driver).
const counterName = "DRV"

type Command struct {
	db      database.Pool
	repo    domain.DriverRepository
	counter CounterUsecase
}

func NewCommand(db database.Pool, repo domain.DriverRepository, counter *counterusecase.Command) *Command {
	return &Command{db: db, repo: repo, counter: counter}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  driverdb.Querier
}

func NewQuery(db database.DB, q driverdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
