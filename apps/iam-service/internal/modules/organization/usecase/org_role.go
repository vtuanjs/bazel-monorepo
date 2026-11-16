package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
	role := domain.NewOrgRole(input, cserver.UserIDFromCtx(ctx))
	return c.repo.InsertOrgRole(ctx, &role)
}

func (c *command) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	result, err := c.repo.RetryUpdateOrgRole(ctx, input.RoleID, func(role *domain.OrgRole) error {
		role.Update(input, cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *command) DeleteOrgRole(ctx context.Context, _, roleID string) (*domain.OrgRole, error) {
	result, err := c.repo.RetryUpdateOrgRole(ctx, roleID, func(role *domain.OrgRole) error {
		return role.SoftDelete(cserver.UserIDFromCtx(ctx), time.Now().UTC())
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
