package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

func (q *query) ListOrganizations(ctx context.Context, input domain.ListOrganizationsInput) ([]*domain.Organization, int64, error) {
	db := q.getDB(ctx)
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrganizations(ctx, db, orgdb.ListOrganizationsParams{
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrganizations(ctx, db)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.Organization, len(rows))
	for i, r := range rows {
		out[i] = orgToDomain(r)
	}
	return out, total, nil
}
