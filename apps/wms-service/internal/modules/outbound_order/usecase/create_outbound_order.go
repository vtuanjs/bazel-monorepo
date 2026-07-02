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
func (c *command) CreateOutboundOrder(ctx context.Context, in domain.CreateOutboundOrderInput) (*domain.OutboundOrderOutput, error) {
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
