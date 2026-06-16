package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

type ffRepo struct {
	db database.Pool
	q  ffdb.Querier
}

func NewPostgres(db database.Pool) domain.FeatureFlagRepository {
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

// ── Repository implementation ──────────────────────────────────────

func (r *ffRepo) GetFeatureFlagByID(ctx context.Context, id string) (*domain.FeatureFlag, error) {
	row, err := r.q.GetFeatureFlagByID(ctx, r.getDB(ctx), ffdb.GetFeatureFlagByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("FEATURE_FLAG_NOT_FOUND", "feature flag not found", nil)
	}
	result := featureFlagToDomain(*row)
	return &result, nil
}

func (r *ffRepo) RetryUpdateFeatureFlag(ctx context.Context, id string, mutateFn func(*domain.FeatureFlag) error) (*domain.FeatureFlag, error) {
	var result *domain.FeatureFlag
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		ff, err := r.GetFeatureFlagByID(txCtx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(ff); err != nil {
			return err // business rule failed, don't retry
		}

		updated, err := r.q.UpdateFeatureFlag(txCtx, transaction.TxFromCtx(txCtx), ffdb.UpdateFeatureFlagParams{
			ID:          ff.ID,
			Description: ff.Description,
			Enabled:     ff.Enabled,
			Inverse:     ff.Inverse,
			UpdatedByID: ff.UpdatedByID,
			Version:     int32(ff.Version),
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match
			// (sqlc emits raw ErrNoRows for non-SELECT :one), i.e. another
			// transaction bumped the version first → retryable conflict.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("FEATURE_FLAG_UPDATE_CONFLICT", "feature flag was updated by another transaction, please retry", nil)
			}
			return err
		}

		mapped := featureFlagToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *ffRepo) ListOrgIDs(ctx context.Context, featureFlagID string) ([]string, error) {
	return r.q.ListOrgsByFlagID(ctx, r.getDB(ctx), ffdb.ListOrgsByFlagIDParams{FeatureFlagID: featureFlagID})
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
