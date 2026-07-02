package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestQuery_FilteringOptions(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return static wms_status and source enum values", func(t *testing.T) {
		sut := &query{}
		// act
		wmsStatuses, sources := sut.FilteringOptions(ctx)
		// assert
		assert.ElementsMatch(t, []string{
			"DRAFT", "NEW", "RECEIVING", "RECEIVED", "IN_PROGRESS", "COMPLETED", "CANCELLED", "ACCEPTED",
		}, wmsStatuses)
		assert.ElementsMatch(t, []string{"WMS", "OMS"}, sources)
	})
}
