package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

func (q *Query) ListOrgConfigs(ctx context.Context, input domain.ListOrgConfigsInput) (*domain.ListOrgConfigsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.db.ListOrgConfigs(ctx, ocdb.ListOrgConfigsParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.db.CountOrgConfigs(ctx, ocdb.CountOrgConfigsParams{OrgID: input.OrgID})
	if err != nil {
		return nil, err
	}
	configs := make([]domain.OrgConfig, len(rows))
	for i, row := range rows {
		configs[i] = domain.OrgConfig{
			ID:          row.ID,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
			DeletedAt:   row.DeletedAt,
			Version:     int(row.Version),
			CreatedByID: row.CreatedByID,
			UpdatedByID: row.UpdatedByID,
			OrgID:       row.OrgID,
			KeyID:       row.KeyID,
			KeyName:     row.KeyName,
			Value:       row.Value,
		}
	}
	return &domain.ListOrgConfigsResult{Items: configs, Total: int(total)}, nil
}
