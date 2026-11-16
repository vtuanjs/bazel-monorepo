package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

// Command holds the feature-flag write usecases.
type Command struct {
	db   database.Pool
	repo domain.FeatureFlagRepository
}

func NewCommand(db database.Pool, repo domain.FeatureFlagRepository) *Command {
	return &Command{db: db, repo: repo}
}

// Query holds the feature-flag read usecases.
type Query struct {
	db database.DB
	q  ffdb.Querier
}

// NewQuery takes the querier so callers (and transport tests) can inject a
// mock; production passes ffdb.New().
func NewQuery(db database.DB, q ffdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
