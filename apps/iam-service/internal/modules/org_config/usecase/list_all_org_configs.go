package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

func (q *query) ListAllOrgConfigs(ctx context.Context, input domain.ListAllOrgConfigsInput) (*domain.ListAllOrgConfigsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListAllOrgConfigs(ctx, q.getDB(ctx), ocdb.ListAllOrgConfigsParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountAllOrgConfigs(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	entries := make([]domain.OrgConfigEntry, len(rows))
	for i, row := range rows {
		entries[i] = orgConfigEntryFromListAllRow(row)
	}
	return &domain.ListAllOrgConfigsResult{Items: entries, Total: int(total)}, nil
}
