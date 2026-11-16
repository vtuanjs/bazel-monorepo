package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// command owns both aggregates: a custom field write cascades into its mappings
// (snapshot refresh on update, delete-with-relink on delete), so they share one
// transaction boundary.
type Command struct {
	db          database.Pool
	repo        domain.CustomFieldRepository
	mappingRepo domain.CustomFieldMappingRepository
	q           customfielddb.Querier
}

func NewCommand(db database.Pool, repo domain.CustomFieldRepository, mappingRepo domain.CustomFieldMappingRepository) *Command {
	return &Command{db: db, repo: repo, mappingRepo: mappingRepo, q: customfielddb.New()}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  customfielddb.Querier
}

func NewQuery(db database.DB, q customfielddb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
