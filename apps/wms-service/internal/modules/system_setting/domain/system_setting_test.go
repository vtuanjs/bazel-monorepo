package domain

import (
	"testing"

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
		s.ReplaceToken("new", "actor-1")
		assert.Equal(t, "new", s.AccessToken)
		if assert.NotNil(t, s.UpdatedByID) {
			assert.Equal(t, "actor-1", *s.UpdatedByID)
		}
	})
}
