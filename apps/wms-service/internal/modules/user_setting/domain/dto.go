package domain

import "time"

type SetUserSettingInput struct {
	OrgID  string
	UserID string
	Key    string
	Data   []byte
}

type UserSettingOutput struct {
	ID        string
	OrgID     string
	UserID    string
	Setting   []byte
	CreatedAt time.Time
	UpdatedAt time.Time
	Version   int32
}
