package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// CompleteInboundOrder transitions an inbound order ACCEPTED → COMPLETED and
// records the quality-control outcome. Rejected from any other starting
// status. Optimistic-locked via RetryUpdateInboundOrder: a concurrent
// transition surfaces as errs.CodeConflictError.
func (c *command) CompleteInboundOrder(ctx context.Context, id, orgID string, version int32, qcStatus domain.EQualityControl) (*domain.InboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateInboundOrder(ctx, id, orgID, func(o *domain.InboundOrder) error {
		if o.Version != version {
			return errs.NewConflictError("INBOUND_ORDER_UPDATE_CONFLICT", "inbound order was updated by another transaction, please retry", nil)
		}
		if !o.WMSStatus.AllowComplete() {
			return errs.NewValidationError("INBOUND_ORDER_INVALID_TRANSITION", "inbound order can only be completed from ACCEPTED", nil)
		}
		o.WMSStatus = domain.InboundStatusCompleted
		o.QCStatus = &qcStatus
		o.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(updated), nil
}
