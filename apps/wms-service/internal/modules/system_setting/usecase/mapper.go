package usecase

import (
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/domain"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
)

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
