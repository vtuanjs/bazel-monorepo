package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

type SaveSystemSettingInput struct {
	OrgID       string
	SettingType Type
	AccessToken string
}

type SystemSettingOutput struct {
	ID          string
	OrgID       string
	SettingType string
	AccessToken string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int32
}

func ToOutput(s *SystemSetting) *SystemSettingOutput {
	if s == nil {
		return nil
	}
	return &SystemSettingOutput{
		ID:          s.ID,
		OrgID:       s.OrgID,
		SettingType: string(s.SettingType),
		AccessToken: s.AccessToken,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
		Version:     s.Version,
	}
}

// Validate checks that the carrier type is known and a token is present.
func (in SaveSystemSettingInput) Validate() error {
	if !in.SettingType.Valid() {
		return errs.NewValidationError("SYSTEM_SETTING_INVALID_TYPE", "unknown system setting type", nil)
	}
	if in.AccessToken == "" {
		return errs.NewValidationError("SYSTEM_SETTING_TOKEN_REQUIRED", "access token is required", nil)
	}
	return nil
}
