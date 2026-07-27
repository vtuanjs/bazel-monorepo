package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetMetadata returns the entry along with its computed `IsUsed` flag — the
// legacy detail endpoint called checkInUsed() rather than a plain find.
func (q *query) GetMetadata(ctx context.Context, id, orgID string) (*domain.MetadataOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetMetadataByID(ctx, db, metadatadb.GetMetadataByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("METADATA_NOT_FOUND", "metadata not found", nil)
	}

	m := domain.Metadata{
		OrgID: row.OrgID,
		En:    row.En,
		Type:  domain.Type(row.Type),
	}
	inUse, err := metadataInUse(ctx, q.q, db, &m)
	if err != nil {
		return nil, err
	}

	out := rowToOutput(*row)
	out.IsUsed = inUse
	return &out, nil
}
