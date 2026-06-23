package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

func (q *query) ListOrgRoles(ctx context.Context, input domain.ListOrgRolesInput) ([]*domain.OrgRole, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrgRoles(ctx, q.getDB(ctx), orgdb.ListOrgRolesParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrgRoles(ctx, q.getDB(ctx))
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.OrgRole, len(rows))
	for i, r := range rows {
		v := orgRoleToDomain(r)
		out[i] = &v
	}
	return out, total, nil
}
