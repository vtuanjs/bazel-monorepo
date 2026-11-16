package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetSystemSetting looks the credential up by carrier, not by id — that is how
// both the cron job and the carrier adapters address it.
//
// It returns nil (not an error) when the org has never stored a token for that
// carrier: the legacy `GetSystemSettingQuery` returned an empty document and
// the callers treat that as "no credential configured".
func (q *query) GetSystemSetting(ctx context.Context, orgID string, settingType domain.Type) (*domain.SystemSettingOutput, error) {
	if !settingType.Valid() {
		return nil, errs.NewValidationError("SYSTEM_SETTING_INVALID_TYPE", "unknown system setting type", nil)
	}

	row, err := q.q.GetSystemSettingByType(ctx, q.getDB(ctx), systemsettingdb.GetSystemSettingByTypeParams{
		OrgID:       orgID,
		SettingType: systemsettingdb.SystemSettingType(settingType),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	out := rowToOutput(*row)
	return &out, nil
}

func rowToOutput(row systemsettingdb.SystemSetting) domain.SystemSettingOutput {
	return domain.SystemSettingOutput{
		ID:          row.ID,
		OrgID:       row.OrgID,
		SettingType: string(row.SettingType),
		AccessToken: row.AccessToken,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		Version:     row.Version,
	}
}
