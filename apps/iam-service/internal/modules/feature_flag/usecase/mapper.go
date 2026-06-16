package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

func featureFlagToDomain(row ffdb.FeatureFlag) domain.FeatureFlag {
	return domain.FeatureFlag{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		Name:        row.Name,
		Description: row.Description,
		Enabled:     row.Enabled,
		Inverse:     row.Inverse,
	}
}

func orgOptionToDomain(row ffdb.ListOrgsForFeatureFlagRow) domain.OrgOption {
	return domain.OrgOption{
		ID:       row.ID,
		Name:     row.Name,
		Selected: row.Selected,
	}
}
