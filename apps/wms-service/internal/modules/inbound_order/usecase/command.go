package usecase

import (
	"context"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CreateInboundOrder persists the inbound-order header (starting status NEW)
// and its line items, then optionally links attachments — all inside a
// single (possibly ambient) transaction.
//
// There is no CreateInboundOrder RPC in this wave: inbound orders are created
// by the OMS→WMS Kafka consumer (wms-6.1-consumer-oms, a later wave). This
// method exists now so that future consumer work has something to call.
func (c *Command) CreateInboundOrder(ctx context.Context, in domain.CreateInboundOrderInput) (*domain.InboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	code, err := c.counter.NextCode(ctx, in.OrgID, "INB")
	if err != nil {
		return nil, err
	}
	o := domain.NewInboundOrder(in.OrgID, code, in, actorID)

	var result *domain.InboundOrderOutput
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		savedHeader, err := c.repo.InsertInboundOrder(txCtx, &o)
		if err != nil {
			return err
		}

		items := make([]domain.InboundOrderItem, 0, len(in.Items))
		for i, itemIn := range in.Items {
			items = append(items, domain.NewInboundOrderItem(in.OrgID, savedHeader.ID, int32(i+1), itemIn))
		}

		savedItems, err := c.repo.InsertInboundOrderItems(txCtx, items)
		if err != nil {
			return err
		}
		savedHeader.Items = savedItems

		if len(in.Attachments) > 0 {
			db := c.getDB(txCtx)
			if _, err := c.attachmentRepo.ReplaceAttachments(txCtx, db, in.OrgID, savedHeader.ID, "INBOUND_ORDER", toAttachmentInputs(in.Attachments)); err != nil {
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

// AcceptInboundOrder transitions an inbound order NEW → ACCEPTED. Any other
// starting status is rejected. Optimistic-locked via RetryUpdateInboundOrder:
// a concurrent transition surfaces as errs.CodeConflictError.
func (c *Command) AcceptInboundOrder(ctx context.Context, id, orgID string, version int32) (*domain.InboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateInboundOrder(ctx, id, orgID, func(o *domain.InboundOrder) error {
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

// CancelInboundOrder transitions an inbound order NEW or ACCEPTED → CANCELLED.
// Rejected from COMPLETED/CANCELLED (or any other status). Optimistic-locked
// via RetryUpdateInboundOrder: a concurrent transition surfaces as
// errs.CodeConflictError.
func (c *Command) CancelInboundOrder(ctx context.Context, id, orgID string, version int32) (*domain.InboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateInboundOrder(ctx, id, orgID, func(o *domain.InboundOrder) error {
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

// CompleteInboundOrder transitions an inbound order ACCEPTED → COMPLETED and
// records the quality-control outcome. Rejected from any other starting
// status. Optimistic-locked via RetryUpdateInboundOrder: a concurrent
// transition surfaces as errs.CodeConflictError.
func (c *Command) CompleteInboundOrder(ctx context.Context, id, orgID string, version int32, qcStatus domain.EQualityControl) (*domain.InboundOrderOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	updated, err := c.repo.RetryUpdateInboundOrder(ctx, id, orgID, func(o *domain.InboundOrder) error {
		if err := o.Complete(version, qcStatus); err != nil {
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
