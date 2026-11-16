//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the metadata usecase needs from the
// counter module: metadata entries carry a sequential display number.
type CounterUsecase interface {
	NextCount(ctx context.Context, orgID, name string) (int32, error)
}

type Command struct {
	db      database.Pool
	repo    domain.MetadataRepository
	q       metadatadb.Querier
	counter CounterUsecase
}

func NewCommand(db database.Pool, repo domain.MetadataRepository, counter *counterusecase.Command) *Command {
	return &Command{db: db, repo: repo, q: metadatadb.New(), counter: counter}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  metadatadb.Querier
}

func NewQuery(db database.DB, q metadatadb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
