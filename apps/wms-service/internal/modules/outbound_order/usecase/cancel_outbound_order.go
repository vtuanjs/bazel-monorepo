package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// CancelOutboundOrder transitions an outbound order NEW or ACCEPTED →
// CANCELLED. Rejected from PICKING/PICKED/PACKING/PACKED/COMPLETED/
// CANCELLED/HANDOVER (or any other status) — those transitions belong to the
// picklist/packing modules, not built here. Optimistic-locked via
// RetryUpdateOutboundOrder: a concurrent transition surfaces as
// errs.CodeConflictError.
func (c *command) CancelOutboundOrder(ctx context.Context, id, orgID string, version int32) (*domain.OutboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateOutboundOrder(ctx, id, orgID, func(o *domain.OutboundOrder) error {
		if o.Version != version {
			return errs.NewConflictError("OUTBOUND_ORDER_UPDATE_CONFLICT", "outbound order was updated by another transaction, please retry", nil)
		}
		if !o.WMSStatus.AllowCancel() {
			return errs.NewValidationError("OUTBOUND_ORDER_INVALID_TRANSITION", "outbound order can only be cancelled from NEW or ACCEPTED", nil)
		}
		o.WMSStatus = domain.OutboundStatusCancelled
		o.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(updated), nil
}
