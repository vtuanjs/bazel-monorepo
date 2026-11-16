package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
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

func rowToOutput(row metadatadb.Metadata) domain.MetadataOutput {
	out := domain.MetadataOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Vi:        row.Vi,
		En:        row.En,
		Type:      string(row.Type),
		System:    row.System,
		Abr:       val.DerefStr(row.Abr),
		Group:     val.DerefStr(row.Group),
		No:        row.No,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Version:   row.Version,
	}
	if row.Priority != nil {
		out.Priority = *row.Priority
	}
	if row.Extra != nil {
		out.Extra = *row.Extra
	}
	return out
}
