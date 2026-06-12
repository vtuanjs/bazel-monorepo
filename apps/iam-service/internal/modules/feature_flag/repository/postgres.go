package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

type ffRepo struct {
	db database.DB
	q  ffdb.Querier
}

func NewPostgres(db database.DB) domain.FeatureFlagRepository {
	return &ffRepo{db: db, q: ffdb.New()}
}

func (r *ffRepo) getDB(ctx context.Context) database.DB {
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

func (r *ffRepo) GetFeatureFlagByIDForCmd(ctx context.Context, id string) (*domain.FeatureFlag, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetFeatureFlagByIDForCmd(ctx, db, ffdb.GetFeatureFlagByIDForCmdParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	result := featureFlagToDomain(*row)
	return &result, nil
}

func (r *ffRepo) SaveFeatureFlag(ctx context.Context, ff *domain.FeatureFlag) (*domain.FeatureFlag, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveFeatureFlag(ctx, db, ffdb.SaveFeatureFlagParams{
		ID:            ff.ID,
		Name:          ff.Name,
		Description:   ff.Description,
		Enabled:       ff.Enabled,
		OrgPercentage: ff.OrgPercentage,
		CreatedByID:   ff.CreatedByID,
		UpdatedByID:   ff.UpdatedByID,
		DeletedAt:     ff.DeletedAt,
	})
	if err != nil {
		return nil, err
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
