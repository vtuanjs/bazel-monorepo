package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type ocRepo struct {
	db ocdb.DBTX
	q  ocdb.Querier
}

func NewPostgres(db ocdb.DBTX) domain.OrgConfigRepository {
	return &ocRepo{db: db, q: ocdb.New(db)}
}

func (r *ocRepo) getDB(ctx context.Context) ocdb.DBTX {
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

// ── mappers ────────────────────────────────────────────────────────

func toConfigKeyDomain(row *ocdb.GetConfigKeyByNameRow) *domain.ConfigKey {
	return &domain.ConfigKey{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		ValueType:   row.ValueType,
	}
}

func toOrgConfigDomain(row *ocdb.OrgConfig, keyName string) *domain.OrgConfig {
	return &domain.OrgConfig{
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
	return toConfigKeyDomain(row), nil
}

func (r *ocRepo) UpsertOrgConfig(ctx context.Context, input domain.SetOrgConfigInput, keyID string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.UpsertOrgConfig(ctx, db, ocdb.UpsertOrgConfigParams{
		OrgID:       input.OrgID,
		KeyID:       keyID,
		Value:       input.Value,
		CreatedByID: ptrString(input.CreatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	return toOrgConfigDomain(row, input.Key), nil
}

func (r *ocRepo) SoftDeleteOrgConfig(ctx context.Context, orgID, key, deletedByID string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.SoftDeleteOrgConfig(ctx, db, ocdb.SoftDeleteOrgConfigParams{
		OrgID:       orgID,
		Name:        key,
		UpdatedByID: ptrString(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	return toOrgConfigDomain(row, key), nil
}

func (r *ocRepo) GetByOrgAndKey(ctx context.Context, orgID, key string) (*domain.OrgConfig, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgConfigByKeyName(ctx, db, ocdb.GetOrgConfigByKeyNameParams{OrgID: orgID, Name: key})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_CONFIG_NOT_FOUND", "org config not found", nil)
	}
	return &domain.OrgConfig{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		OrgID:       row.OrgID,
		KeyID:       row.KeyID,
		KeyName:     row.KeyName,
		Value:       row.Value,
	}, nil
}

func (r *ocRepo) ListOrgConfigs(ctx context.Context, input domain.ListOrgConfigsInput) (*domain.ListOrgConfigsResult, error) {
	db := r.getDB(ctx)
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListOrgConfigs(ctx, db, ocdb.ListOrgConfigsParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.q.CountOrgConfigs(ctx, db, ocdb.CountOrgConfigsParams{OrgID: input.OrgID})
	if err != nil {
		return nil, err
	}
	configs := make([]domain.OrgConfig, len(rows))
	for i, row := range rows {
		configs[i] = domain.OrgConfig{
			ID:          row.ID,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
			DeletedAt:   row.DeletedAt,
			Version:     int(row.Version),
			CreatedByID: row.CreatedByID,
			UpdatedByID: row.UpdatedByID,
			OrgID:       row.OrgID,
			KeyID:       row.KeyID,
			KeyName:     row.KeyName,
			Value:       row.Value,
		}
	}
	return &domain.ListOrgConfigsResult{Items: configs, Total: int(total)}, nil
}
