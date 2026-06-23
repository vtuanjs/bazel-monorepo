package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

func (c *command) DeleteRuleLabel(ctx context.Context, id string) error {
	_, err := c.repo.RetryUpdateRuleLabel(ctx, id, func(l *domain.RuleLabel) error {
		now := time.Now()
		l.DeletedAt = &now
		l.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
