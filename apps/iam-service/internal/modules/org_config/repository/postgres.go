package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type ocRepo struct {
	db database.DB
	q  ocdb.Querier
}

func NewPostgres(db database.DB) domain.OrgConfigRepository {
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

func toOrgConfigDomain(row ocdb.OrgConfig, keyName string) domain.OrgConfig {
	return domain.OrgConfig{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		OrgID:       row.OrgID,
		KeyID:       row.KeyID,
		KeyName:     keyName,
		Value:       row.Value,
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

func (r *ocRepo) GetOrgConfigByKeyNameForCmd(ctx context.Context, orgID, keyName string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgConfigByKeyNameForCmd(ctx, db, ocdb.GetOrgConfigByKeyNameForCmdParams{OrgID: orgID, Name: keyName})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := toOrgConfigDomain(*row, keyName)
	return &result, nil
}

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
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := toOrgConfigDomain(*row, cfg.KeyName)
	return &result, nil
}
