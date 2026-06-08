package usecase

import (
	"context"

	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetOrgMember(ctx context.Context, orgID, memberID string) (*orgdb.OrgMember, error) {
	row, err := q.db.GetOrgMemberByID(ctx, orgdb.GetOrgMemberByIDParams{ID: memberID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	return row, nil
}
