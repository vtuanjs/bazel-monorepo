package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

func (q *query) ListOrgConfigs(ctx context.Context, input domain.ListOrgConfigsInput) (*domain.ListOrgConfigsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListOrgConfigs(ctx, q.getDB(ctx), ocdb.ListOrgConfigsParams{
		OrgID:   input.OrgID,
		KeyName: input.Key,
		Lmt:     limit,
		Off:     int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountOrgConfigs(ctx, q.getDB(ctx), ocdb.CountOrgConfigsParams{
		OrgID:   input.OrgID,
		KeyName: input.Key,
	})
	if err != nil {
		return nil, err
	}
	configs := make([]domain.OrgConfig, len(rows))
	for i, row := range rows {
		configs[i] = orgConfigFromListRow(row)
	}
	return &domain.ListOrgConfigsResult{Items: configs, Total: int(total)}, nil
}
