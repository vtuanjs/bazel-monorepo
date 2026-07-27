//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type SystemSettingCommandPort interface {
	SaveSystemSetting(ctx context.Context, in SaveSystemSettingInput) (*SystemSettingOutput, error)
}

type SystemSettingQueryPort interface {
	GetSystemSetting(ctx context.Context, orgID string, settingType Type) (*SystemSettingOutput, error)
}
