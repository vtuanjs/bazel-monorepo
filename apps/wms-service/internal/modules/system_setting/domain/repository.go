//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type SystemSettingRepository interface {
	GetSystemSettingByID(ctx context.Context, id, orgID string) (*SystemSetting, error)
	InsertSystemSetting(ctx context.Context, s *SystemSetting) (*SystemSetting, error)
	RetryUpdateSystemSetting(ctx context.Context, id, orgID string, mutateFn func(*SystemSetting) error) (*SystemSetting, error)
}
