package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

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
		ValueType:       row.ValueType,
		TotalOrgConfigs: row.TotalOrgConfigs,
	}
}

func configKeySummaryFromGetRow(row ocdb.GetConfigKeyByNameWithCountRow) domain.ConfigKeySummary {
	return domain.ConfigKeySummary{
		ID:              row.ID,
		Name:            row.Name,
		Description:     row.Description,
		ValueType:       row.ValueType,
		TotalOrgConfigs: row.TotalOrgConfigs,
	}
}
