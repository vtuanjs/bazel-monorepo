package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateOrganization(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	org := domain.NewOrganization(input, cserver.UserIDFromCtx(ctx))
	return c.repo.InsertOrganization(ctx, &org)
}

func (c *Command) UpdateOrganization(ctx context.Context, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	result, err := c.repo.RetryUpdateOrganization(ctx, input.ID, func(org *domain.Organization) error {
		org.Update(input)
		org.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Command) DeleteOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	result, err := c.repo.RetryUpdateOrganization(ctx, id, func(org *domain.Organization) error {
		org.SoftDelete()
		org.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
