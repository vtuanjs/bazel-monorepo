package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrgRole(ctx context.Context, _, roleID string) (*domain.OrgRole, error) {
	role, err := c.repo.GetOrgRoleByIDForCmd(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if err := role.ValidateDelete(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	role.DeletedAt = &now
	actorID := cserver.UserIDFromCtx(ctx)
	role.UpdatedByID = &actorID
	return c.repo.SaveOrgRole(ctx, role)
}
