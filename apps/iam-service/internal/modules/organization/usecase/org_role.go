package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
	role := domain.NewOrgRole(input, cserver.UserIDFromCtx(ctx))
	return c.repo.InsertOrgRole(ctx, &role)
}

func (c *Command) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	result, err := c.repo.RetryUpdateOrgRole(ctx, input.RoleID, func(role *domain.OrgRole) error {
		role.Update(input)
		role.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Command) DeleteOrgRole(ctx context.Context, roleID string) (*domain.OrgRole, error) {
	result, err := c.repo.RetryUpdateOrgRole(ctx, roleID, func(role *domain.OrgRole) error {
		if err := role.SoftDelete(); err != nil {
			return err
		}
		role.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
