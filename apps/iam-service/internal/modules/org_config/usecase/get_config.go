package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetConfig(ctx context.Context, key string) (*domain.ConfigKeySummary, error) {
	row, err := q.q.GetConfigKeyByNameWithCount(ctx, q.getDB(ctx), ocdb.GetConfigKeyByNameWithCountParams{Name: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CONFIG_KEY_NOT_FOUND", "config key not found", nil)
	}
	result := configKeySummaryFromGetRow(*row)
	return &result, nil
}
