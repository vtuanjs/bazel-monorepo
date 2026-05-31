package usecase

import (
	"context"
	"time"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (c *Command) Update(ctx context.Context, id string, in domain.UpdateInput) (*domain.UserOutput, error) {
	u, err := c.Users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.FirstName = in.FirstName
	u.LastName = in.LastName
	u.UpdatedAt = time.Now().UTC()
	if err := c.Users.Update(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}
