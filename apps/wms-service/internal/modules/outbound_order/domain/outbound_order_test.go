package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestOutboundOrder_Accept(t *testing.T) {
	t.Parallel()

	t.Run("return nil and accept when order is NEW", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 3}
		err := o.Accept(3)
		assert.NoError(t, err)
		assert.Equal(t, OutboundStatusAccepted, o.WMSStatus)
		assert.Nil(t, o.UpdatedByID)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 4}
		err := o.Accept(3)
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_UPDATE_CONFLICT"))
		assert.Equal(t, OutboundStatusNew, o.WMSStatus)
	})

	t.Run("return invalid transition when order is not NEW", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusPicking, Version: 3}
		err := o.Accept(3)
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_INVALID_TRANSITION"))
		assert.Nil(t, o.UpdatedByID)
	})
}

func TestOutboundOrder_Cancel(t *testing.T) {
	t.Parallel()

	t.Run("return nil and cancel when order is NEW", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 1}
		err := o.Cancel(1)
		assert.NoError(t, err)
		assert.Equal(t, OutboundStatusCancelled, o.WMSStatus)
		assert.Nil(t, o.UpdatedByID)
	})

	t.Run("return nil and cancel when order is ACCEPTED", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusAccepted, Version: 1}
		err := o.Cancel(1)
		assert.NoError(t, err)
		assert.Equal(t, OutboundStatusCancelled, o.WMSStatus)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 2}
		err := o.Cancel(1)
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_UPDATE_CONFLICT"))
	})

	t.Run("return invalid transition when order is already picking", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusPicking, Version: 1}
		err := o.Cancel(1)
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_INVALID_TRANSITION"))
	})
}

func TestOutboundOrder_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := OutboundOrder{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
