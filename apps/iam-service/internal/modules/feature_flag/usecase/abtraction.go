package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

type command struct {
	db   *database.DBPool
	repo domain.FeatureFlagRepository
}

func NewCommand(db *database.DBPool, repo domain.FeatureFlagRepository) *command {
	return &command{db: db, repo: repo}
}

type query struct {
	db database.DB
	q  ffdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: ffdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
