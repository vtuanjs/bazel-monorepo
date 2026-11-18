package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestInboundOrder_Accept(t *testing.T) {
	t.Parallel()

	t.Run("return nil and accept when order is NEW", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusNew, Version: 3}
		err := o.Accept(3)
		assert.NoError(t, err)
		assert.Equal(t, InboundStatusAccepted, o.WMSStatus)
		assert.Nil(t, o.UpdatedByID)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusNew, Version: 4}
		err := o.Accept(3)
		assert.True(t, errs.IsKey(err, "INBOUND_ORDER_UPDATE_CONFLICT"))
		assert.Equal(t, InboundStatusNew, o.WMSStatus)
	})

	t.Run("return invalid transition when order is not NEW", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusCompleted, Version: 3}
		err := o.Accept(3)
		assert.True(t, errs.IsKey(err, "INBOUND_ORDER_INVALID_TRANSITION"))
		assert.Nil(t, o.UpdatedByID)
	})
}

func TestInboundOrder_Cancel(t *testing.T) {
	t.Parallel()

	t.Run("return nil and cancel when order is NEW", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusNew, Version: 1}
		err := o.Cancel(1)
		assert.NoError(t, err)
		assert.Equal(t, InboundStatusCancelled, o.WMSStatus)
		assert.Nil(t, o.UpdatedByID)
	})

	t.Run("return nil and cancel when order is ACCEPTED", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusAccepted, Version: 1}
		err := o.Cancel(1)
		assert.NoError(t, err)
		assert.Equal(t, InboundStatusCancelled, o.WMSStatus)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusNew, Version: 2}
		err := o.Cancel(1)
		assert.True(t, errs.IsKey(err, "INBOUND_ORDER_UPDATE_CONFLICT"))
	})

	t.Run("return invalid transition when order is already cancelled", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusCancelled, Version: 1}
		err := o.Cancel(1)
		assert.True(t, errs.IsKey(err, "INBOUND_ORDER_INVALID_TRANSITION"))
	})
}

func TestInboundOrder_Complete(t *testing.T) {
	t.Parallel()

	t.Run("return nil and complete with qc status when order is ACCEPTED", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusAccepted, Version: 2}
		err := o.Complete(2, QCFullReceived)
		assert.NoError(t, err)
		assert.Equal(t, InboundStatusCompleted, o.WMSStatus)
		assert.Equal(t, QCFullReceived, *o.QCStatus)
		assert.Nil(t, o.UpdatedByID)
	})

	t.Run("return conflict when version is stale", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusAccepted, Version: 3}
		err := o.Complete(2, QCFullReceived)
		assert.True(t, errs.IsKey(err, "INBOUND_ORDER_UPDATE_CONFLICT"))
	})

	t.Run("return invalid transition when order is not ACCEPTED", func(t *testing.T) {
		o := &InboundOrder{WMSStatus: InboundStatusNew, Version: 2}
		err := o.Complete(2, QCFullReceived)
		assert.True(t, errs.IsKey(err, "INBOUND_ORDER_INVALID_TRANSITION"))
		assert.Nil(t, o.QCStatus)
	})
}

func TestInboundOrder_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := InboundOrder{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
