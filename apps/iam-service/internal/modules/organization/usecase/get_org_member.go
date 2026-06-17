package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetOrgMember(ctx context.Context, orgID, memberID string) (*domain.OrgMember, error) {
	row, err := q.querier.GetOrgMemberByID(ctx, q.getDB(ctx), orgdb.GetOrgMemberByIDParams{ID: memberID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	result := orgMemberToDomain(*row)
	roleIDs, err := q.querier.ListRoleIDsByMember(ctx, q.getDB(ctx), orgdb.ListRoleIDsByMemberParams{OrgMemberID: result.ID})
	if err != nil {
		return nil, err
	}
	result.RoleIDs = roleIDs
	return &result, nil
}
