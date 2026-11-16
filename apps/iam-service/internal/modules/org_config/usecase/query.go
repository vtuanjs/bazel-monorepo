package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetConfig(ctx context.Context, key string) (*domain.ConfigKeySummary, error) {
	row, err := q.q.GetConfigKeyByIDWithCount(ctx, q.getDB(ctx), ocdb.GetConfigKeyByIDWithCountParams{ID: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CONFIG_KEY_NOT_FOUND", "config key not found", nil)
	}
	result := configKeySummaryFromGetByIDRow(*row)
	return &result, nil
}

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

func (q *query) GetOrgConfig(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	row, err := q.q.GetOrgConfigByKeyName(ctx, q.getDB(ctx), ocdb.GetOrgConfigByKeyNameParams{OrgID: orgID, Name: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := orgConfigFromKeyNameRow(*row)
	return &result, nil
}

func (q *query) ListOrgConfigs(ctx context.Context, input domain.ListOrgConfigsInput) (*domain.ListOrgConfigsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListOrgConfigs(ctx, q.getDB(ctx), ocdb.ListOrgConfigsParams{
		OrgID: input.OrgID,
		KeyID: input.KeyID,
		Lmt:   limit,
		Off:   int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountOrgConfigs(ctx, q.getDB(ctx), ocdb.CountOrgConfigsParams{
		OrgID: input.OrgID,
		KeyID: input.KeyID,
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

func orgConfigFromKeyNameRow(row ocdb.GetOrgConfigByKeyNameRow) domain.OrgConfig {
	return domain.OrgConfig{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		OrgID:       row.OrgID,
		KeyID:       row.KeyID,
		KeyName:     row.KeyName,
		Value:       row.Value,
	}
}

func orgConfigFromListRow(row ocdb.ListOrgConfigsRow) domain.OrgConfig {
	return domain.OrgConfig{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		OrgID:       row.OrgID,
		KeyID:       row.KeyID,
		KeyName:     row.KeyName,
		Value:       row.Value,
	}
}

func orgConfigEntryFromListAllRow(row ocdb.ListAllOrgConfigsRow) domain.OrgConfigEntry {
	return domain.OrgConfigEntry{
		OrgID:   row.OrgID,
		KeyName: row.KeyName,
		Value:   row.Value,
	}
}

func configKeySummaryFromListRow(row ocdb.ListConfigKeysRow) domain.ConfigKeySummary {
	return domain.ConfigKeySummary{
		ID:              row.ID,
		Name:            row.Name,
		Description:     row.Description,
		TotalOrgConfigs: row.TotalOrgConfigs,
	}
}

func configKeySummaryFromGetByIDRow(row ocdb.GetConfigKeyByIDWithCountRow) domain.ConfigKeySummary {
	return domain.ConfigKeySummary{
		ID:              row.ID,
		Name:            row.Name,
		Description:     row.Description,
		TotalOrgConfigs: row.TotalOrgConfigs,
	}
}
