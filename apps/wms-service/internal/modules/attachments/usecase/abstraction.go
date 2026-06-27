package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// Command is the write-path usecase for the attachments module.
type Command struct {
	db   database.Pool
	repo domain.AttachmentRepository
}

func NewCommand(db database.Pool, repo domain.AttachmentRepository) *Command {
	return &Command{db: db, repo: repo}
}

func (c *Command) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return c.db
}
