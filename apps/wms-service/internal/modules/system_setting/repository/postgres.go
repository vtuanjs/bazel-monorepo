package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

type systemSettingRepo struct {
	db database.Pool
	q  systemsettingdb.Querier
}

func NewPostgres(db database.Pool) domain.SystemSettingRepository {
	return &systemSettingRepo{db: db, q: systemsettingdb.New()}
}

func (r *systemSettingRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func rowToDomain(row systemsettingdb.SystemSetting) domain.SystemSetting {
	return domain.SystemSetting{
		ID:          row.ID,
		OrgID:       row.OrgID,
		SettingType: domain.Type(row.SettingType),
		AccessToken: row.AccessToken,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
	}
}

func (r *systemSettingRepo) GetSystemSettingByID(ctx context.Context, id, orgID string) (*domain.SystemSetting, error) {
	row, err := r.q.GetSystemSettingByID(ctx, r.getDB(ctx), systemsettingdb.GetSystemSettingByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("SYSTEM_SETTING_NOT_FOUND", "system setting not found", nil)
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *systemSettingRepo) InsertSystemSetting(ctx context.Context, s *domain.SystemSetting) (*domain.SystemSetting, error) {
	row, err := r.q.InsertSystemSetting(ctx, r.getDB(ctx), systemsettingdb.InsertSystemSettingParams{
		ID:          s.ID,
		OrgID:       s.OrgID,
		SettingType: systemsettingdb.SystemSettingType(s.SettingType),
		AccessToken: s.AccessToken,
		CreatedByID: s.CreatedByID,
		UpdatedByID: s.UpdatedByID,
	})
	if err != nil {
		// uq_system_settings_org_type: another writer created the row for this
		// carrier first. The save usecase turns this into an update.
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("SYSTEM_SETTING_ALREADY_EXISTS", "system setting already exists for this type", nil)
		}
		return nil, err
	}
	result := rowToDomain(*row)
	return &result, nil
}

func (r *systemSettingRepo) RetryUpdateSystemSetting(ctx context.Context, id, orgID string, mutateFn func(*domain.SystemSetting) error) (*domain.SystemSetting, error) {
	var result *domain.SystemSetting
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		s, err := r.GetSystemSettingByID(txCtx, id, orgID)
		if err != nil {
			return err
		}

		if err := mutateFn(s); err != nil {
			return err
		}

		updated, err := r.q.UpdateSystemSetting(txCtx, transaction.TxFromCtx(txCtx), systemsettingdb.UpdateSystemSettingParams{
			ID:          s.ID,
			OrgID:       s.OrgID,
			AccessToken: s.AccessToken,
			UpdatedByID: s.UpdatedByID,
			Version:     s.Version,
			NewVersion:  s.Version + 1,
		})
		if err != nil {
			// UPDATE ... RETURNING yields no row when id+version don't match.
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("SYSTEM_SETTING_UPDATE_CONFLICT", "system setting was updated by another transaction, please retry", nil)
			}
			return err
		}

		mapped := rowToDomain(*updated)
		result = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
