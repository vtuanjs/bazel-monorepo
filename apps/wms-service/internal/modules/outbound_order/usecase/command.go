package usecase

import (
	"context"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CreateOutboundOrder persists the outbound-order header (starting status
// NEW) and its line items, then optionally links attachments — all inside a
// single (possibly ambient) transaction.
//
// There is no plain CreateOutboundOrder RPC in this wave: outbound orders are
// created by a future OMS→WMS integration, or via CreateFromBatchOrder (which
// calls this same method with BatchOrderID/BatchOrder set on the input).
func (c *Command) CreateOutboundOrder(ctx context.Context, in domain.CreateOutboundOrderInput) (*domain.OutboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	code, err := c.counter.NextCode(ctx, in.OrgID, "OUT")
	if err != nil {
		return nil, err
	}
	o := domain.NewOutboundOrder(in.OrgID, code, in, actorID)

	var result *domain.OutboundOrderOutput
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		savedHeader, err := c.repo.InsertOutboundOrder(txCtx, &o)
		if err != nil {
			return err
		}

		items := make([]domain.OutboundOrderItem, 0, len(in.Items))
		for i, itemIn := range in.Items {
			items = append(items, domain.NewOutboundOrderItem(in.OrgID, savedHeader.ID, int32(i+1), itemIn))
		}

		savedItems, err := c.repo.InsertOutboundOrderItems(txCtx, items)
		if err != nil {
			return err
		}
		savedHeader.Items = savedItems

		if len(in.Attachments) > 0 {
			db := c.getDB(txCtx)
			if _, err := c.attachmentRepo.ReplaceAttachments(txCtx, db, in.OrgID, savedHeader.ID, "OUTBOUND_ORDER", toAttachmentInputs(in.Attachments)); err != nil {
				return err
			}
		}

		result = domain.ToOutput(savedHeader)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFromBatchOrder creates an outbound order carrying the denormalized
// batch_order_id/batch_order fields already on the table. The `batch_order`
// module (wms-4.2-batch-order) doesn't exist yet in this codebase — it's a
// later wave — so batch_order_id is accepted as an opaque string with no
// validation against a real batch_orders table; it's the caller's
// responsibility to pass one that exists once that module ships.
//
// This simply delegates to the same internal create-order path as
// CreateOutboundOrder, reusing CreateOutboundOrderInput (which already
// carries BatchOrderID/BatchOrder).
func (c *Command) CreateFromBatchOrder(ctx context.Context, in domain.CreateOutboundOrderInput) (*domain.OutboundOrderOutput, error) {
	return c.CreateOutboundOrder(ctx, in)
}

// AcceptOutboundOrder transitions an outbound order NEW → ACCEPTED. Any other
// starting status is rejected. Optimistic-locked via
// RetryUpdateOutboundOrder: a concurrent transition surfaces as
// errs.CodeConflictError.
func (c *Command) AcceptOutboundOrder(ctx context.Context, id, orgID string, version int32) (*domain.OutboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateOutboundOrder(ctx, id, orgID, func(o *domain.OutboundOrder) error {
		if err := o.Accept(version); err != nil {
			return err
		}
		o.MarkUpdated(actorID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(updated), nil
}

// CancelOutboundOrder transitions an outbound order NEW or ACCEPTED →
// CANCELLED. Rejected from PICKING/PICKED/PACKING/PACKED/COMPLETED/
// CANCELLED/HANDOVER (or any other status) — those transitions belong to the
// picklist/packing modules, not built here. Optimistic-locked via
// RetryUpdateOutboundOrder: a concurrent transition surfaces as
// errs.CodeConflictError.
func (c *Command) CancelOutboundOrder(ctx context.Context, id, orgID string, version int32) (*domain.OutboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateOutboundOrder(ctx, id, orgID, func(o *domain.OutboundOrder) error {
		if err := o.Cancel(version); err != nil {
			return err
		}
		o.MarkUpdated(actorID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(updated), nil
}

func toAttachmentInputs(items []domain.AttachmentItemInput) []attachmentsdomain.AttachmentInput {
	out := make([]attachmentsdomain.AttachmentInput, len(items))
	for i, item := range items {
		out[i] = attachmentsdomain.AttachmentInput{
			URL:      item.URL,
			Name:     item.Name,
			FileType: item.FileType,
			Size:     item.Size,
		}
	}
	return out
}
