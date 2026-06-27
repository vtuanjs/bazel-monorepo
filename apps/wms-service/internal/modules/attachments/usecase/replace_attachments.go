package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// ReplaceAttachments replaces all attachments for (orgID, refID, refType) inside a single transaction.
func (c *Command) ReplaceAttachments(ctx context.Context, orgID, refID, refType string, items []domain.AttachmentInput) ([]domain.Attachment, error) {
	var result []domain.Attachment
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		db := c.getDB(txCtx)
		out, err := c.repo.ReplaceAttachments(txCtx, db, orgID, refID, refType, items)
		if err != nil {
			return err
		}
		result = out
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
