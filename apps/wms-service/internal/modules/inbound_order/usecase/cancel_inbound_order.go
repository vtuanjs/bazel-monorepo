package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// CancelInboundOrder transitions an inbound order NEW or ACCEPTED → CANCELLED.
// Rejected from COMPLETED/CANCELLED (or any other status). Optimistic-locked
// via RetryUpdateInboundOrder: a concurrent transition surfaces as
// errs.CodeConflictError.
func (c *command) CancelInboundOrder(ctx context.Context, id, orgID string, version int32) (*domain.InboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateInboundOrder(ctx, id, orgID, func(o *domain.InboundOrder) error {
		if o.Version != version {
			return errs.NewConflictError("INBOUND_ORDER_UPDATE_CONFLICT", "inbound order was updated by another transaction, please retry", nil)
		}
		if !o.WMSStatus.AllowCancel() {
			return errs.NewValidationError("INBOUND_ORDER_INVALID_TRANSITION", "inbound order can only be cancelled from NEW or ACCEPTED", nil)
		}
		o.WMSStatus = domain.InboundStatusCancelled
		o.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(updated), nil
}
