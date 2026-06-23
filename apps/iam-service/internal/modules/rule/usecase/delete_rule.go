package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) DeleteRule(ctx context.Context, id string) error {
	_, err := c.repo.RetryUpdateRule(ctx, id, func(r *domain.Rule) error {
		now := time.Now()
		r.DeletedAt = &now
		r.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
