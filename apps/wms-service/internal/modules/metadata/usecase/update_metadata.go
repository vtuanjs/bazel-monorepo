package usecase

import (
	"context"
	"strings"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (c *command) UpdateMetadata(ctx context.Context, in domain.UpdateMetadataInput) (*domain.MetadataOutput, error) {
	result, err := c.repo.RetryUpdateMetadata(ctx, in.ID, in.OrgID, func(m *domain.Metadata) error {
		// Seeded reference data is not editable (legacy: PermissionDeniedError).
		if m.System {
			return errs.NewForbiddenError("METADATA_SYSTEM_READONLY", "system metadata cannot be modified", nil)
		}

		// Renaming an entry that products already reference would orphan them.
		inUse, err := metadataInUse(ctx, c.q, c.getDB(ctx), m)
		if err != nil {
			return err
		}
		if inUse {
			return errs.NewForbiddenError("METADATA_IN_USE", "metadata is referenced by a product and cannot be modified", nil)
		}

		vi, en := in.Vi, in.En
		if m.Type == domain.TypeProductUOM {
			vi, en = strings.ToLower(vi), strings.ToLower(en)
		}
		m.Vi = vi
		m.En = en
		m.Abr = in.Abr
		m.Priority = in.Priority
		m.Group = in.Group
		m.Extra = in.Extra

		actorID := cserver.UserIDFromCtx(ctx)
		m.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
