package repository

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

type ffRepo struct{ q ffdb.Querier }

func NewPostgres(q ffdb.Querier) domain.FeatureFlagRepository {
	return &ffRepo{q}
}

// ── helpers ────────────────────────────────────────────────────────

func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ── mapper ─────────────────────────────────────────────────────────

func toDomain(row *ffdb.FeatureFlag) *domain.FeatureFlag {
	return &domain.FeatureFlag{
		ID:            row.ID,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
		DeletedAt:     row.DeletedAt,
		Version:       int(row.Version),
		CreatedByID:   row.CreatedByID,
		UpdatedByID:   row.UpdatedByID,
		Name:          row.Name,
		Description:   row.Description,
		Enabled:       row.Enabled,
		OrgPercentage: row.OrgPercentage,
	}
}

// ── Repository implementation ──────────────────────────────────────

func (r *ffRepo) GetByID(ctx context.Context, id string) (*domain.FeatureFlag, error) {
	row, err := r.q.GetFeatureFlagByID(ctx, ffdb.GetFeatureFlagByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	return toDomain(row), nil
}

func (r *ffRepo) GetByName(ctx context.Context, name string) (*domain.FeatureFlag, error) {
	row, err := r.q.GetFeatureFlagByName(ctx, ffdb.GetFeatureFlagByNameParams{Name: name})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	return toDomain(row), nil
}

func (r *ffRepo) Update(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	row, err := r.q.UpdateFeatureFlag(ctx, ffdb.UpdateFeatureFlagParams{
		ID:            input.ID,
		Description:   ptrString(input.Description),
		Enabled:       input.Enabled,
		OrgPercentage: int16(input.OrgPercentage),
		UpdatedByID:   ptrString(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	return toDomain(row), nil
}

func (r *ffRepo) List(ctx context.Context, input domain.ListFeatureFlagsInput) (*domain.ListFeatureFlagsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListFeatureFlags(ctx, ffdb.ListFeatureFlagsParams{
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.q.CountFeatureFlags(ctx)
	if err != nil {
		return nil, err
	}
	flags := make([]domain.FeatureFlag, len(rows))
	for i, row := range rows {
		flags[i] = *toDomain(row)
	}
	return &domain.ListFeatureFlagsResult{Items: flags, Total: int(total)}, nil
}

func (r *ffRepo) AddOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) error {
	for _, orgID := range orgIDs {
		if err := r.q.InsertFeatureFlagOrg(ctx, ffdb.InsertFeatureFlagOrgParams{
			FeatureFlagID: featureFlagID,
			OrgID:         orgID,
			CreatedByID:   ptrString(createdByID),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *ffRepo) RemoveOrgs(ctx context.Context, featureFlagID string, orgIDs []string) error {
	for _, orgID := range orgIDs {
		if err := r.q.DeleteFeatureFlagOrg(ctx, ffdb.DeleteFeatureFlagOrgParams{
			FeatureFlagID: featureFlagID,
			OrgID:         orgID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *ffRepo) ListOrgsByFlagID(ctx context.Context, featureFlagID string) ([]string, error) {
	return r.q.ListOrgsByFlagID(ctx, ffdb.ListOrgsByFlagIDParams{FeatureFlagID: featureFlagID})
}

func (r *ffRepo) ExistsFeatureFlagOrg(ctx context.Context, featureFlagID, orgID string) (bool, error) {
	return r.q.ExistsFeatureFlagOrg(ctx, ffdb.ExistsFeatureFlagOrgParams{
		FeatureFlagID: featureFlagID,
		OrgID:         orgID,
	})
}
