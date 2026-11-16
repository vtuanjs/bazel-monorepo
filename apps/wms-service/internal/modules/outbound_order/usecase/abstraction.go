//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the outbound_order usecase needs
// from the counter module to mint the header `code`.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

type Command struct {
	db             database.Pool
	repo           domain.OutboundOrderRepository
	counter        CounterUsecase
	attachmentRepo attachmentsdomain.AttachmentRepository
}

// NewCommand creates a command with the given dependencies.
func NewCommand(db database.Pool, repo domain.OutboundOrderRepository, counter CounterUsecase, attachmentRepo attachmentsdomain.AttachmentRepository) *Command {
	return &Command{db: db, repo: repo, counter: counter, attachmentRepo: attachmentRepo}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type Query struct {
	db database.DB
	q  outbounddb.Querier
}

// NewQuery creates a query with a database pool and sqlc querier.
func NewQuery(db database.DB, q outbounddb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
