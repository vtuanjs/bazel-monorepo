package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

// Command holds the org-config write usecases.
type Command struct {
	db   database.DB
	q    ocdb.Querier
	repo domain.OrgConfigRepository
}

// NewCommand takes the querier so callers (and transport tests) can inject a
// mock; production passes ocdb.New().
func NewCommand(db database.DB, q ocdb.Querier, repo domain.OrgConfigRepository) *Command {
	return &Command{db: db, q: q, repo: repo}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

// Query holds the org-config read usecases.
type Query struct {
	db database.DB
	q  ocdb.Querier
}

// NewQuery takes the querier so callers (and transport tests) can inject a
// mock; production passes ocdb.New().
func NewQuery(db database.DB, q ocdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
