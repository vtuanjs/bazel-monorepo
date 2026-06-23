package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

func (q *query) ListConfigs(ctx context.Context, input domain.ListConfigsInput) (*domain.ListConfigsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListConfigKeys(ctx, q.getDB(ctx), ocdb.ListConfigKeysParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountConfigKeys(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	items := make([]domain.ConfigKeySummary, len(rows))
	for i, row := range rows {
		items[i] = configKeySummaryFromListRow(row)
	}
	return &domain.ListConfigsResult{Items: items, Total: int(total)}, nil
}
