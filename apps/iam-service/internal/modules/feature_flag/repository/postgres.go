package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

type ffRepo struct {
	db ffdb.DBTX
	q  ffdb.Querier
}

func NewPostgres(db ffdb.DBTX) domain.FeatureFlagRepository {
	return &ffRepo{db: db, q: ffdb.New(db)}
}

func (r *ffRepo) getDB(ctx context.Context) ffdb.DBTX {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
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
	db := r.getDB(ctx)
	row, err := r.q.GetFeatureFlagByID(ctx, db, ffdb.GetFeatureFlagByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	return toDomain(row), nil
}

func (r *ffRepo) GetByName(ctx context.Context, name string) (*domain.FeatureFlag, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetFeatureFlagByName(ctx, db, ffdb.GetFeatureFlagByNameParams{Name: name})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	return toDomain(row), nil
}

func (r *ffRepo) Update(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	db := r.getDB(ctx)
	row, err := r.q.UpdateFeatureFlag(ctx, db, ffdb.UpdateFeatureFlagParams{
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
	db := r.getDB(ctx)
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListFeatureFlags(ctx, db, ffdb.ListFeatureFlagsParams{
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.q.CountFeatureFlags(ctx, db)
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
	db := r.getDB(ctx)
	for _, orgID := range orgIDs {
		if err := r.q.InsertFeatureFlagOrg(ctx, db, ffdb.InsertFeatureFlagOrgParams{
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
	db := r.getDB(ctx)
	for _, orgID := range orgIDs {
		if err := r.q.DeleteFeatureFlagOrg(ctx, db, ffdb.DeleteFeatureFlagOrgParams{
			FeatureFlagID: featureFlagID,
			OrgID:         orgID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *ffRepo) ListOrgsByFlagID(ctx context.Context, featureFlagID string) ([]string, error) {
	db := r.getDB(ctx)
	return r.q.ListOrgsByFlagID(ctx, db, ffdb.ListOrgsByFlagIDParams{FeatureFlagID: featureFlagID})
}

func (r *ffRepo) ExistsFeatureFlagOrg(ctx context.Context, featureFlagID, orgID string) (bool, error) {
	db := r.getDB(ctx)
	return r.q.ExistsFeatureFlagOrg(ctx, db, ffdb.ExistsFeatureFlagOrgParams{
		FeatureFlagID: featureFlagID,
		OrgID:         orgID,
	})
}
