package domain

import (
	"encoding/json"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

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

// Validate checks the key is present and the data is valid JSON. The value is
// concatenated into the document with `||`, so it must be valid JSON or the
// statement fails inside Postgres with an opaque error.
func (in SetUserSettingInput) Validate() error {
	if in.Key == "" {
		return errs.NewValidationError("USER_SETTING_KEY_REQUIRED", "setting key is required", nil)
	}
	if !json.Valid(in.Data) {
		return errs.NewValidationError("USER_SETTING_INVALID_JSON", "setting data must be valid JSON", nil)
	}
	return nil
}
