package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

func (q *Query) ListOrgMembers(ctx context.Context, input domain.ListOrgMembersInput) ([]*orgdb.OrgMember, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.db.ListOrgMembers(ctx, orgdb.ListOrgMembersParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.db.CountOrgMembers(ctx, orgdb.CountOrgMembersParams{OrgID: input.OrgID})
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
