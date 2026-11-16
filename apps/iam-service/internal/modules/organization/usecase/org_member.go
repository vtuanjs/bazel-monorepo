package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateOrgMember(ctx context.Context, input domain.CreateOrgMemberInput) (*domain.OrgMember, error) {
	member := domain.NewOrgMember(input, cserver.UserIDFromCtx(ctx))
	return c.repo.InsertOrgMember(ctx, &member)
}

func (c *command) UpdateOrgMember(ctx context.Context, input domain.UpdateOrgMemberInput) (*domain.OrgMember, error) {
	result, err := c.repo.RetryUpdateOrgMember(ctx, input.MemberID, func(member *domain.OrgMember) error {
		member.Update(input, cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *command) DeleteOrgMember(ctx context.Context, _, memberID string) (*domain.OrgMember, error) {
	result, err := c.repo.RetryUpdateOrgMember(ctx, memberID, func(member *domain.OrgMember) error {
		member.SoftDelete(cserver.UserIDFromCtx(ctx), time.Now().UTC())
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
