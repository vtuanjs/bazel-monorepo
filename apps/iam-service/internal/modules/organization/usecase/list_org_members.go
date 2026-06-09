package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

func (q *query) ListOrgMembers(ctx context.Context, input domain.ListOrgMembersInput) ([]*domain.OrgMember, int64, error) {
	db := q.getDB(ctx)
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrgMembers(ctx, db, orgdb.ListOrgMembersParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrgMembers(ctx, db, orgdb.CountOrgMembersParams{OrgID: input.OrgID})
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.OrgMember, len(rows))
	for i, r := range rows {
		out[i] = orgMemberToDomain(r)
	}
	return out, total, nil
}
