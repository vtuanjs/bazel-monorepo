package usecase

import (
	"context"

	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetOrganization(ctx context.Context, id string) (*orgdb.Organization, error) {
	row, err := q.db.GetOrganizationByID(ctx, orgdb.GetOrganizationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	return row, nil
}
