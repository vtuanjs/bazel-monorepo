package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type ocRepo struct {
	db ocdb.DBTX
	q  ocdb.Querier
}

func NewPostgres(db ocdb.DBTX) domain.OrgConfigRepository {
	return &ocRepo{db: db, q: ocdb.New()}
}

func (r *ocRepo) getDB(ctx context.Context) ocdb.DBTX {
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

func (r *ocRepo) UpsertOrgConfig(ctx context.Context, input domain.SetOrgConfigInput, keyID string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.UpsertOrgConfig(ctx, db, ocdb.UpsertOrgConfigParams{
		OrgID:       input.OrgID,
		KeyID:       keyID,
		Value:       input.Value,
		CreatedByID: val.PtrStr(input.CreatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := toOrgConfigDomain(*row, input.Key)
	return &result, nil
}

func (r *ocRepo) SoftDeleteOrgConfig(ctx context.Context, orgID, key, deletedByID string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.SoftDeleteOrgConfig(ctx, db, ocdb.SoftDeleteOrgConfigParams{
		OrgID:       orgID,
		Name:        key,
		UpdatedByID: val.PtrStr(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	result := toOrgConfigDomain(*row, key)
	return &result, nil
}
