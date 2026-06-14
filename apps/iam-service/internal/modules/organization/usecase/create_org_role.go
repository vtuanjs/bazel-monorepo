package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
	role := domain.NewOrgRole(input)
	actorID := cserver.UserIDFromCtx(ctx)
	role.CreatedByID = &actorID
	return c.repo.InsertOrgRole(ctx, &role)
}
