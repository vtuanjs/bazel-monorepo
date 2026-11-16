package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestUserCode_Validate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("return nil when code is unused and unexpired", func(t *testing.T) {
		c := UserCode{ExpiresAt: now.Add(time.Minute)}
		assert.NoError(t, c.Validate(now))
	})

	t.Run("return conflict when code already used", func(t *testing.T) {
		used := now.Add(-time.Minute)
		c := UserCode{ExpiresAt: now.Add(time.Minute), UsedAt: &used}
		assert.True(t, errs.IsKey(c.Validate(now), "USER_CODE_ALREADY_USED"))
	})

	t.Run("return not found when code expired", func(t *testing.T) {
		c := UserCode{ExpiresAt: now.Add(-time.Second)}
		assert.True(t, errs.IsKey(c.Validate(now), "USER_CODE_NOT_FOUND"))
	})

	t.Run("return not found when code expires exactly now", func(t *testing.T) {
		c := UserCode{ExpiresAt: now}
		assert.True(t, errs.IsKey(c.Validate(now), "USER_CODE_NOT_FOUND"))
	})
}
