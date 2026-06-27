package usecase

import (
	"context"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CounterUsecase is the minimal interface the partner usecase needs from the counter module.
type CounterUsecase interface {
	NextCode(ctx context.Context, orgID, name string) (string, error)
}

type Command struct {
	db             database.Pool
	repo           domain.PartnerRepository
	counter        CounterUsecase
	attachmentRepo attachmentsdomain.AttachmentRepository
}

func NewCommand(db database.Pool, repo domain.PartnerRepository, counter *counterusecase.Command, attachmentRepo attachmentsdomain.AttachmentRepository) *Command {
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
	q  partnerdb.Querier
}

func NewQuery(db database.DB) *Query {
	return &Query{db: db, q: partnerdb.New()}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}
