package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestOutboundOrder_Accept(t *testing.T) {
	t.Parallel()

	t.Run("return nil and accept when order is NEW", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 3}
		err := o.Accept(3, "actor-1")
		assert.NoError(t, err)
		assert.Equal(t, OutboundStatusAccepted, o.WMSStatus)
		assert.Equal(t, "actor-1", *o.UpdatedByID)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 4}
		err := o.Accept(3, "actor-1")
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_UPDATE_CONFLICT"))
		assert.Equal(t, OutboundStatusNew, o.WMSStatus)
	})

	t.Run("return invalid transition when order is not NEW", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusPicking, Version: 3}
		err := o.Accept(3, "actor-1")
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_INVALID_TRANSITION"))
		assert.Nil(t, o.UpdatedByID)
	})
}

func TestOutboundOrder_Cancel(t *testing.T) {
	t.Parallel()

	t.Run("return nil and cancel when order is NEW", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 1}
		err := o.Cancel(1, "actor-1")
		assert.NoError(t, err)
		assert.Equal(t, OutboundStatusCancelled, o.WMSStatus)
		assert.Equal(t, "actor-1", *o.UpdatedByID)
	})

	t.Run("return nil and cancel when order is ACCEPTED", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusAccepted, Version: 1}
		err := o.Cancel(1, "actor-1")
		assert.NoError(t, err)
		assert.Equal(t, OutboundStatusCancelled, o.WMSStatus)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusNew, Version: 2}
		err := o.Cancel(1, "actor-1")
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_UPDATE_CONFLICT"))
	})

	t.Run("return invalid transition when order is already picking", func(t *testing.T) {
		o := &OutboundOrder{WMSStatus: OutboundStatusPicking, Version: 1}
		err := o.Cancel(1, "actor-1")
		assert.True(t, errs.IsKey(err, "OUTBOUND_ORDER_INVALID_TRANSITION"))
	})
}
