package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

func (q *query) ListOrganizations(ctx context.Context, input domain.ListOrganizationsInput) ([]*domain.Organization, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrganizations(ctx, q.getDB(ctx), orgdb.ListOrganizationsParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrganizations(ctx, q.getDB(ctx))
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.Organization, len(rows))
	for i, r := range rows {
		v := orgToDomain(r)
		out[i] = &v
	}
	return out, total, nil
}
