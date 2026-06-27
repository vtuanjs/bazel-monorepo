package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
)

// ListAttachments returns all non-deleted attachments for (orgID, refID, refType) ordered by seq.
func (c *Command) ListAttachments(ctx context.Context, orgID, refID, refType string) ([]domain.Attachment, error) {
	db := c.getDB(ctx)
	return c.repo.ListAttachments(ctx, db, orgID, refID, refType)
}
