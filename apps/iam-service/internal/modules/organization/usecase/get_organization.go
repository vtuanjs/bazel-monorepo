package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	row, err := q.querier.GetOrganizationByID(ctx, q.getDB(ctx), orgdb.GetOrganizationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	result := orgToDomain(*row)
	return &result, nil
}
