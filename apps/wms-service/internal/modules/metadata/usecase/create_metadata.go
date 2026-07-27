package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// metadataNoOffset matches the legacy pipeline, which minted user-created
// entries as `counter + 1000` to keep them above the seeded system rows.
const metadataNoOffset = 1000

func (c *command) CreateMetadata(ctx context.Context, in domain.CreateMetadataInput) (*domain.MetadataOutput, error) {
	if !in.Type.Valid() {
		return nil, errs.NewValidationError("METADATA_INVALID_TYPE", "unknown metadata type", nil)
	}

	actorID := cserver.UserIDFromCtx(ctx)

	// The counter is keyed by type, so each type carries its own sequence.
	count, err := c.counter.NextCount(ctx, in.OrgID, string(in.Type))
	if err != nil {
		return nil, err
	}

	m := domain.NewMetadata(in.OrgID, in, count+metadataNoOffset, actorID)
	saved, err := c.repo.InsertMetadata(ctx, &m)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}
