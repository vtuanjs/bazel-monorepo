package domain

import "time"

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
