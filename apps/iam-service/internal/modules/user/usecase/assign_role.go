package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (c *Command) AssignRole(ctx context.Context, in domain.AssignRoleInput) (*domain.UserOutput, error) {
	u, err := c.Users.FindByID(ctx, in.UserID)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	exists, err := c.Roles.RoleExistsByID(ctx, in.RoleID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrRoleNotFound
	}
	for _, existing := range u.Roles {
		if existing.ID == in.RoleID {
			return nil, domain.ErrRoleAlreadyAssigned
		}
	}
	u.Roles = append(u.Roles, domain.Role{ID: in.RoleID})
	u.UpdatedAt = time.Now().UTC()
	if err := c.Users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}
