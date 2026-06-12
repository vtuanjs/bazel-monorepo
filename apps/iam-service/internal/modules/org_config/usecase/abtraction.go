package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type command struct {
	db   *database.DBPool
	repo domain.OrgConfigRepository
}

func NewCommand(db *database.DBPool, repo domain.OrgConfigRepository) *command {
	return &command{db: db, repo: repo}
}

type query struct {
	db database.DB
	q  ocdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: ocdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
