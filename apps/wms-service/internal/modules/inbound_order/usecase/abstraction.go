//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package usecase

import (
	"context"

	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the inbound_order usecase needs
// from the counter module to mint the header `code`.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

type command struct {
	db             database.Pool
	repo           domain.InboundOrderRepository
	counter        CounterUsecase
	attachmentRepo attachmentsdomain.AttachmentRepository
}

// NewCommand creates a command with the given dependencies.
func NewCommand(db database.Pool, repo domain.InboundOrderRepository, counter CounterUsecase, attachmentRepo attachmentsdomain.AttachmentRepository) *command {
	return &command{db: db, repo: repo, counter: counter, attachmentRepo: attachmentRepo}
}

func (c *command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}

type query struct {
	db database.DB
	q  inbounddb.Querier
}

// NewQuery creates a query with a database pool and sqlc querier.
func NewQuery(db database.DB) *query {
	return &query{db: db, q: inbounddb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
