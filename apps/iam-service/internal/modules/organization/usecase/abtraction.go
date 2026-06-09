package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type command struct {
	db   *database.DBPool
	repo domain.OrgRepository
}

func NewCommand(db *database.DBPool, repo domain.OrgRepository) *command {
	return &command{db: db, repo: repo}
}

type query struct {
	db      *database.DBPool
	querier orgdb.Querier
}

func NewQuery(db *database.DBPool) *query {
	return &query{db: db, querier: orgdb.New(db)}
}

func (q *query) getDB(ctx context.Context) orgdb.DBTX {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
