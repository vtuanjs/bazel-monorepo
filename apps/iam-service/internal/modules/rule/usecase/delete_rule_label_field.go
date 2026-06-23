package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) DeleteRuleLabelField(ctx context.Context, id string) error {
	_, err := c.repo.RetryUpdateRuleLabelField(ctx, id, func(f *domain.RuleLabelField) error {
		now := time.Now()
		f.DeletedAt = &now
		f.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
