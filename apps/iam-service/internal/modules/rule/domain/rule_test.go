package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestValidateRuleName(t *testing.T) {
	t.Parallel()

	t.Run("accept a lowercase key-like slug", func(t *testing.T) {
		assert.NoError(t, ValidateRuleName("alpha_high_amount"))
	})

	t.Run("accept an uppercase / mixed-case slug", func(t *testing.T) {
		assert.NoError(t, ValidateRuleName("AlphaHighAmount"))
	})

	t.Run("accept a slug with digits", func(t *testing.T) {
		assert.NoError(t, ValidateRuleName("rule_v2"))
	})

	t.Run("return validation error when name is empty", func(t *testing.T) {
		err := ValidateRuleName("")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_REQUIRED"))
	})

	t.Run("return validation error when name has spaces", func(t *testing.T) {
		err := ValidateRuleName("alpha high amount")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_INVALID"))
	})

	t.Run("return validation error when name starts with a digit", func(t *testing.T) {
		err := ValidateRuleName("2nd_rule")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_INVALID"))
	})

	t.Run("return validation error when name has a hyphen", func(t *testing.T) {
		err := ValidateRuleName("alpha-high")
		assert.True(t, errs.IsValidationError(err))
		assert.True(t, errs.IsKey(err, "RULE_NAME_INVALID"))
	})
}
