package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestSetUserSettingInput_Validate(t *testing.T) {
	t.Parallel()

	t.Run("return nil when key is present and data is valid JSON", func(t *testing.T) {
		in := SetUserSettingInput{Key: "theme", Data: []byte(`{"dark":true}`)}
		assert.NoError(t, in.Validate())
	})

	t.Run("return validation error when the key is empty", func(t *testing.T) {
		in := SetUserSettingInput{Data: []byte(`{}`)}
		err := in.Validate()
		assert.True(t, errs.IsValidationError(err))
		assert.ErrorContains(t, err, "USER_SETTING_KEY_REQUIRED")
	})

	t.Run("return validation error when the data is not valid JSON", func(t *testing.T) {
		in := SetUserSettingInput{Key: "theme", Data: []byte(`{not json`)}
		err := in.Validate()
		assert.True(t, errs.IsValidationError(err))
		assert.ErrorContains(t, err, "USER_SETTING_INVALID_JSON")
	})
}
