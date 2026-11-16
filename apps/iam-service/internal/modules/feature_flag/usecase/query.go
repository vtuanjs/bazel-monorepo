package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *Query) GetFeatureFlag(ctx context.Context, id string) (*domain.FeatureFlag, error) {
	row, err := q.q.GetFeatureFlagByID(ctx, q.getDB(ctx), ffdb.GetFeatureFlagByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	result := featureFlagToDomain(*row)
	return &result, nil
}

// GetFeatureFlagOrgIDs returns the list of org IDs explicitly enabled for the given feature flag.
func (q *Query) GetFeatureFlagOrgIDs(ctx context.Context, featureFlagID string) ([]string, error) {
	return q.q.ListOrgsByFlagID(ctx, q.getDB(ctx), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: featureFlagID})
}

func (q *Query) ListFeatureFlags(ctx context.Context, input domain.ListFeatureFlagsInput) (*domain.ListFeatureFlagsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListFeatureFlags(ctx, q.getDB(ctx), ffdb.ListFeatureFlagsParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountFeatureFlags(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	flags := make([]domain.FeatureFlag, len(rows))
	for i, row := range rows {
		flags[i] = featureFlagToDomain(row)
	}
	return &domain.ListFeatureFlagsResult{Items: flags, Total: int(total)}, nil
}

// ListOrgs returns a paginated list of organizations for the flag-admin picker,
// each marked with whether it is currently linked to the given feature flag.
func (q *Query) ListOrgs(ctx context.Context, input domain.ListOrgsInput) (*domain.ListOrgsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.q.ListOrgsForFeatureFlag(ctx, q.getDB(ctx), ffdb.ListOrgsForFeatureFlagParams{
		FeatureFlagID: input.FeatureFlagID,
		Limit:         limit,
		Offset:        int32(input.Offset),
	})
	if err != nil {
		return nil, err
	}
	total, err := q.q.CountOrgs(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	orgs := make([]domain.OrgOption, len(rows))
	for i, row := range rows {
		orgs[i] = orgOptionToDomain(row)
	}
	return &domain.ListOrgsResult{Items: orgs, Total: int(total)}, nil
}

func (q *Query) GetAllOrgsForFlag(ctx context.Context, featureFlagID string) (*domain.GetAllOrgsForFlagResult, error) {
	rows, err := q.q.GetOrgsForFlag(ctx, q.getDB(ctx), ffdb.GetOrgsForFlagParams{FeatureFlagID: featureFlagID})
	if err != nil {
		return nil, err
	}
	items := make([]domain.OrgItem, len(rows))
	for i, r := range rows {
		items[i] = domain.OrgItem{ID: r.ID, Name: r.Name}
	}
	return &domain.GetAllOrgsForFlagResult{Items: items}, nil
}

// IsFeatureEnabled evaluates whether a feature flag is active for the given org.
//
// Evaluation order:
//  1. Flag not found → false (not an error)
//  2. deleted_at IS NOT NULL → false
//  3. enabled == false → false (global kill-switch)
//  4. inverse == true  (denylist) → false when the org is listed, otherwise true
//  5. inverse == false (allowlist) → true when the org is listed, otherwise false
func (q *Query) IsFeatureEnabled(ctx context.Context, name string, orgID string) (bool, error) {
	row, err := q.q.GetFeatureFlagByName(ctx, q.getDB(ctx), ffdb.GetFeatureFlagByNameParams{Name: name})
	if err != nil {
		return false, err
	}
	if row == nil {
		return false, nil
	}
	flag := featureFlagToDomain(*row)
	if !flag.IsLive() {
		return false, nil
	}

	listed, err := q.q.ExistsFeatureFlagOrg(ctx, q.getDB(ctx), ffdb.ExistsFeatureFlagOrgParams{
		FeatureFlagID: flag.ID,
		OrgID:         orgID,
	})
	if err != nil {
		return false, err
	}

	return flag.EnabledForOrg(listed), nil
}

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
