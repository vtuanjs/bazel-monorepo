package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrgRole(ctx context.Context, _, roleID string) (*domain.OrgRole, error) {
	result, err := c.repo.RetryUpdateOrgRole(ctx, roleID, func(role *domain.OrgRole) error {
		if err := role.ValidateDelete(); err != nil {
			return err
		}
		now := time.Now().UTC()
		role.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		role.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
