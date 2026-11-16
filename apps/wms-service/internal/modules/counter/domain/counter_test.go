package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCounter_Code(t *testing.T) {
	t.Parallel()

	t.Run("return name, date and zero-padded value when formatted", func(t *testing.T) {
		c := Counter{Name: "PO", LastDate: time.Date(2026, 6, 26, 0, 0, 0, 0, time.UTC), CurrentVal: 1}
		assert.Equal(t, "PO/20260626/00001", c.Code())
	})

	t.Run("return unpadded value when it exceeds five digits", func(t *testing.T) {
		c := Counter{Name: "WZ", LastDate: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), CurrentVal: 123456}
		assert.Equal(t, "WZ/20260102/123456", c.Code())
	})
}
