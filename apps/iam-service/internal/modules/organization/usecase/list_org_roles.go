package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

func (q *Query) ListOrgRoles(ctx context.Context, input domain.ListOrgRolesInput) ([]*orgdb.OrgRole, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.db.ListOrgRoles(ctx, orgdb.ListOrgRolesParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.db.CountOrgRoles(ctx, orgdb.CountOrgRolesParams{OrgID: input.OrgID})
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
