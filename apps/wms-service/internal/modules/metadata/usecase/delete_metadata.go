package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (c *command) DeleteMetadata(ctx context.Context, in domain.DeleteMetadataInput) error {
	_, err := c.repo.RetryUpdateMetadata(ctx, in.ID, in.OrgID, func(m *domain.Metadata) error {
		if m.System {
			return errs.NewForbiddenError("METADATA_SYSTEM_READONLY", "system metadata cannot be deleted", nil)
		}

		inUse, err := metadataInUse(ctx, c.q, c.getDB(ctx), m)
		if err != nil {
			return err
		}
		if inUse {
			return errs.NewForbiddenError("METADATA_IN_USE", "metadata is referenced by a product and cannot be deleted", nil)
		}

		now := time.Now()
		m.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		m.UpdatedByID = &actorID
		return nil
	})
	return err
}
