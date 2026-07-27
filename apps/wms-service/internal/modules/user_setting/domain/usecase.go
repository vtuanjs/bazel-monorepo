//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type UserSettingCommandPort interface {
	SetUserSetting(ctx context.Context, in SetUserSettingInput) (*UserSettingOutput, error)
}

type UserSettingQueryPort interface {
	// GetUserSetting returns nil when the caller has never saved a setting.
	GetUserSetting(ctx context.Context, orgID, userID string) (*UserSettingOutput, error)
}
