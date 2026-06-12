package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetOrgRole(ctx context.Context, _, roleID string) (*domain.OrgRole, error) {
	row, err := q.querier.GetOrgRoleByID(ctx, q.getDB(ctx), orgdb.GetOrgRoleByIDParams{ID: roleID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	result := orgRoleToDomain(*row)
	return &result, nil
}
