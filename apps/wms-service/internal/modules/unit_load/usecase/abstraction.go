package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	uldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// Command handles write-path operations for unit loads.
// It holds the repo (for write operations) and a counter command for code generation.
type Command struct {
	db      database.Pool
	repo    domain.UnitLoadRepository
	counter *usecase.Command
}

// NewCommand creates a Command with the given dependencies.
func NewCommand(db database.Pool, repo domain.UnitLoadRepository, counter *usecase.Command) *Command {
	return &Command{db: db, repo: repo, counter: counter}
}

// Query handles read-path operations using the sqlc querier directly.
type Query struct {
	db database.Pool
	q  uldb.Querier
}

// NewQuery creates a Query with a database pool and sqlc querier.
func NewQuery(db database.Pool) *Query {
	return &Query{db: db, q: uldb.New()}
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
