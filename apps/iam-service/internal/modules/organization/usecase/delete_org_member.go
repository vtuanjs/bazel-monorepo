package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) DeleteOrgMember(ctx context.Context, _, memberID string) (*domain.OrgMember, error) {
	result, err := c.repo.RetryUpdateOrgMember(ctx, memberID, func(member *domain.OrgMember) error {
		now := time.Now().UTC()
		member.DeletedAt = &now
		actorID := cserver.UserIDFromCtx(ctx)
		member.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
