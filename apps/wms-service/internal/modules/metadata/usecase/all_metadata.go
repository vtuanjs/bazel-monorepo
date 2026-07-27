package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
)

// AllMetadata returns every matching entry, unpaged — the legacy `POST
// /metadata/all` surface used to populate dropdowns.
func (q *query) AllMetadata(ctx context.Context, in domain.AllMetadataInput) ([]domain.MetadataOutput, error) {
	rows, err := q.q.AllMetadata(ctx, q.getDB(ctx), metadatadb.AllMetadataParams{
		OrgID:  in.OrgID,
		Type:   dbType(in.Type),
		Search: optionalStr(in.Search),
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.MetadataOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, nil
}
