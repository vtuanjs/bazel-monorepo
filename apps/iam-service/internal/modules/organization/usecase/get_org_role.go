package usecase

import (
	"context"

	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetOrgRole(ctx context.Context, orgID, roleID string) (*orgdb.OrgRole, error) {
	row, err := q.db.GetOrgRoleByID(ctx, orgdb.GetOrgRoleByIDParams{ID: roleID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	return row, nil
}
