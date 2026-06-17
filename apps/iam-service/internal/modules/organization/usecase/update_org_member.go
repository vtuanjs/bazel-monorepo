package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) UpdateOrgMember(ctx context.Context, input domain.UpdateOrgMemberInput) (*domain.OrgMember, error) {
	result, err := c.repo.RetryUpdateOrgMember(ctx, input.MemberID, func(member *domain.OrgMember) error {
		member.RoleIDs = input.RoleIDs
		member.JobTitle = val.PtrStr(input.JobTitle)
		isMainContact := input.IsMainContact
		member.IsMainContact = &isMainContact
		actorID := cserver.UserIDFromCtx(ctx)
		member.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
