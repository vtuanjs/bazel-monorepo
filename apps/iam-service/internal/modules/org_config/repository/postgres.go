package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type ocRepo struct {
	db database.Pool
	q  ocdb.Querier
}

func NewPostgres(db database.Pool) domain.OrgConfigRepository {
	return &ocRepo{db: db, q: ocdb.New()}
}

func (r *ocRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

// ── mappers ────────────────────────────────────────────────────────

func toConfigKeyDomain(row ocdb.GetConfigKeyByNameRow) domain.ConfigKey {
	return domain.ConfigKey{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		ValueType:   row.ValueType,
	}
}

// orgConfigRowToDomain maps a base org_configs row (no JOIN, so KeyName is not
// selected) into the domain aggregate. Shared by GetOrgConfigByID,
// UpdateOrgConfig (CAS RETURNING) and SaveOrgConfig — KeyName is supplied
// separately by the caller (it lives on config_keys, reached only via JOIN).
func orgConfigRowToDomain(id string, createdAt time.Time, updatedAt, deletedAt *time.Time, version int32, createdByID, updatedByID *string, orgID, keyID, value, keyName string) domain.OrgConfig {
	return domain.OrgConfig{
		ID:          id,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		DeletedAt:   deletedAt,
		Version:     version,
		CreatedByID: createdByID,
		UpdatedByID: updatedByID,
		OrgID:       orgID,
		KeyID:       keyID,
		KeyName:     keyName,
		Value:       value,
	}
}

// ── Repository implementation ──────────────────────────────────────

func (r *ocRepo) GetConfigKeyByName(ctx context.Context, name string) (*domain.ConfigKey, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetConfigKeyByName(ctx, db, ocdb.GetConfigKeyByNameParams{Name: name})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CONFIG_KEY_NOT_FOUND", "config key not found", nil)
	}
	result := toConfigKeyDomain(*row)
	return &result, nil
}

// GetOrgConfigByKeyName resolves a live config by its (org, key-name) business
// key via the JOIN query, so the returned aggregate carries KeyName.
func (r *ocRepo) GetOrgConfigByKeyName(ctx context.Context, orgID, keyName string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgConfigByKeyName(ctx, db, ocdb.GetOrgConfigByKeyNameParams{OrgID: orgID, Name: keyName})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := orgConfigRowToDomain(row.ID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version, row.CreatedByID, row.UpdatedByID, row.OrgID, row.KeyID, row.Value, row.KeyName)
	return &result, nil
}

// GetOrgConfigByID loads a live config by PK. It is the base-table read reused
// as the load-before-mutate step of RetryUpdateOrgConfig; KeyName is empty
// because the base query carries no JOIN.
func (r *ocRepo) GetOrgConfigByID(ctx context.Context, id string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgConfigByID(ctx, db, ocdb.GetOrgConfigByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := orgConfigRowToDomain(row.ID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version, row.CreatedByID, row.UpdatedByID, row.OrgID, row.KeyID, row.Value, "")
	return &result, nil
}

// SaveOrgConfig is the upsert by the (org_id, key_id) business key — the
// create-or-update entry point for a config. The ON CONFLICT branch bumps
// version on an existing row.
func (r *ocRepo) SaveOrgConfig(ctx context.Context, cfg domain.OrgConfig) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveOrgConfig(ctx, db, ocdb.SaveOrgConfigParams{
		OrgID:       cfg.OrgID,
		KeyID:       cfg.KeyID,
		Value:       cfg.Value,
		CreatedByID: cfg.CreatedByID,
		UpdatedByID: cfg.UpdatedByID,
		DeletedAt:   cfg.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ORG_CONFIG_ALREADY_EXISTS", "org config already exists", nil)
		}
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := orgConfigRowToDomain(row.ID, row.CreatedAt, row.UpdatedAt, row.DeletedAt, row.Version, row.CreatedByID, row.UpdatedByID, row.OrgID, row.KeyID, row.Value, cfg.KeyName)
	return &result, nil
}

func (r *ocRepo) RetryUpdateOrgConfig(ctx context.Context, id string, mutateFn func(*domain.OrgConfig) error) (*domain.OrgConfig, error) {
	var result *domain.OrgConfig
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		cfg, err := r.GetOrgConfigByID(ctx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(cfg); err != nil {
			return err // business rule failed, don't retry
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateOrgConfig(txCtx, txFromCtx, ocdb.UpdateOrgConfigParams{
			ID:          cfg.ID,
			Value:       cfg.Value,
			UpdatedByID: cfg.UpdatedByID,
			DeletedAt:   cfg.DeletedAt,
			Version:     cfg.Version,
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match
			// (sqlc emits raw ErrNoRows for non-SELECT :one), i.e. another
			// transaction bumped the version first → retryable conflict.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("ORG_CONFIG_UPDATE_CONFLICT", "org config was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ORG_CONFIG_ALREADY_EXISTS", "org config already exists", nil)
			}
			return err
		}

		// UpdateOrgConfig RETURNING carries no KeyName (no JOIN); preserve the
		// KeyName carried on the mutated aggregate (set by the caller).
		mapper := orgConfigRowToDomain(updated.ID, updated.CreatedAt, updated.UpdatedAt, updated.DeletedAt, updated.Version, updated.CreatedByID, updated.UpdatedByID, updated.OrgID, updated.KeyID, updated.Value, cfg.KeyName)
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
