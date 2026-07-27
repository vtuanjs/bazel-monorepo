package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
)

func (q *query) ListMetadata(ctx context.Context, in domain.ListMetadataInput) ([]domain.MetadataOutput, int32, error) {
	db := q.getDB(ctx)

	typeFilter := dbType(in.Type)
	search := optionalStr(in.Search)

	total, err := q.q.CountMetadata(ctx, db, metadatadb.CountMetadataParams{
		OrgID:  in.OrgID,
		Type:   typeFilter,
		Search: search,
	})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListMetadata(ctx, db, metadatadb.ListMetadataParams{
		OrgID:  in.OrgID,
		Type:   typeFilter,
		Search: search,
		Lmt:    in.Limit,
		Off:    in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.MetadataOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, int32(total), nil
}

// dbType converts an optional domain type filter into the sqlc enum pointer
// the dynamic filter expects; nil means "no type filter".
func dbType(t *domain.Type) *metadatadb.MetadataType {
	if t == nil {
		return nil
	}
	v := metadatadb.MetadataType(*t)
	return &v
}

// optionalStr returns nil for an empty string so the dynamic filter skips the
// clause entirely rather than matching on '%%'.
func optionalStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
