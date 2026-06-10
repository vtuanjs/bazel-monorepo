package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *command) UpdateOrgMember(ctx context.Context, input domain.UpdateOrgMemberInput) (*domain.OrgMember, error) {
	member, err := c.repo.GetOrgMemberByIDForCmd(ctx, input.MemberID)
	if err != nil {
		return nil, err
	}
	member.RoleID = input.RoleID
	member.JobTitle = val.PtrStr(input.JobTitle)
	isMainContact := input.IsMainContact
	member.IsMainContact = &isMainContact
	actorID := cserver.UserIDFromCtx(ctx)
	member.UpdatedByID = &actorID
	return c.repo.SaveOrgMember(ctx, member)
}
