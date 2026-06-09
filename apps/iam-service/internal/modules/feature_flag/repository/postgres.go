package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

type ffRepo struct {
	db ffdb.DBTX
	q  ffdb.Querier
}

func NewPostgres(db ffdb.DBTX) domain.FeatureFlagRepository {
	return &ffRepo{db: db, q: ffdb.New()}
}

func (r *ffRepo) getDB(ctx context.Context) ffdb.DBTX {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

// ── mapper ─────────────────────────────────────────────────────────

func featureFlagToDomain(row ffdb.FeatureFlag) domain.FeatureFlag {
	return domain.FeatureFlag{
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
	result := featureFlagToDomain(*row)
	return &result, nil
}

func (r *ffRepo) Update(ctx context.Context, input domain.UpdateFeatureFlagInput) (*domain.FeatureFlag, error) {
	db := r.getDB(ctx)
	row, err := r.q.UpdateFeatureFlag(ctx, db, ffdb.UpdateFeatureFlagParams{
		ID:            input.ID,
		Description:   val.PtrStr(input.Description),
		Enabled:       input.Enabled,
		OrgPercentage: int16(input.OrgPercentage),
		UpdatedByID:   val.PtrStr(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	result := featureFlagToDomain(*row)
	return &result, nil
}

func (r *ffRepo) AddOrgs(ctx context.Context, featureFlagID string, orgIDs []string, createdByID string) error {
	db := r.getDB(ctx)
	for _, orgID := range orgIDs {
		if err := r.q.InsertFeatureFlagOrg(ctx, db, ffdb.InsertFeatureFlagOrgParams{
			FeatureFlagID: featureFlagID,
			OrgID:         orgID,
			CreatedByID:   val.PtrStr(createdByID),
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
