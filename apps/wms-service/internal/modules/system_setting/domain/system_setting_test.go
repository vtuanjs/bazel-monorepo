package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestSaveSystemSettingInput_Validate(t *testing.T) {
	t.Parallel()

	t.Run("return nil when type is known and token is present", func(t *testing.T) {
		in := SaveSystemSettingInput{SettingType: TypeAhamoveAccessToken, AccessToken: "tok"}
		assert.NoError(t, in.Validate())
	})

	t.Run("return validation error when the setting type is unknown", func(t *testing.T) {
		in := SaveSystemSettingInput{SettingType: "BOGUS", AccessToken: "tok"}
		err := in.Validate()
		assert.True(t, errs.IsValidationError(err))
		assert.ErrorContains(t, err, "SYSTEM_SETTING_INVALID_TYPE")
	})

	t.Run("return validation error when the access token is empty", func(t *testing.T) {
		in := SaveSystemSettingInput{SettingType: TypeNinjavanAccessToken}
		err := in.Validate()
		assert.True(t, errs.IsValidationError(err))
		assert.ErrorContains(t, err, "SYSTEM_SETTING_TOKEN_REQUIRED")
	})
}

func TestSystemSetting_ReplaceToken(t *testing.T) {
	t.Parallel()

	t.Run("return setting with new token and actor when token is replaced", func(t *testing.T) {
		s := &SystemSetting{AccessToken: "old"}
		s.ReplaceToken("new")
		assert.Equal(t, "new", s.AccessToken)
		assert.Nil(t, s.UpdatedByID)
	})
}

func TestSystemSetting_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := SystemSetting{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
