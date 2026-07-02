package usecase

import (
	"context"
	"fmt"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	inventorydomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// CreateAdjustRequest persists the adjust-request header and its line items,
// then emits one ADJUST_IN/ADJUST_OUT inventory_trans ledger entry per item —
// all inside a single (possibly ambient) transaction.
func (c *command) CreateAdjustRequest(ctx context.Context, in domain.CreateAdjustRequestInput) (*domain.AdjustRequestOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	code, err := c.counter.NextCode(ctx, in.OrgID, "ADJ")
	if err != nil {
		return nil, err
	}
	ar := domain.NewAdjustRequest(in.OrgID, code, in.Remark, actorID)

	var result *domain.AdjustRequestOutput
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		savedHeader, err := c.repo.InsertAdjustRequest(txCtx, &ar)
		if err != nil {
			return err
		}

		items := make([]domain.AdjustRequestItem, 0, len(in.Items))
		for i, itemIn := range in.Items {
			items = append(items, domain.NewAdjustRequestItem(in.OrgID, savedHeader.ID, int32(i+1), itemIn, actorID))
		}

		savedItems, err := c.repo.InsertAdjustRequestItems(txCtx, items)
		if err != nil {
			return err
		}

		for i := range savedItems {
			item := savedItems[i]
			_, err := c.inventory.IncreaseInventory(txCtx, inventorydomain.CreateInventoryTransInput{
				OrgID:          in.OrgID,
				InventoryID:    item.InventoryID,
				ItemCode:       item.Code,
				ItemName:       val.DerefStr(item.Name),
				ItemPackageHU:  item.PackageHU,
				ItemExpiryDate: item.AdjustExpiryDate,
				Quantity:       item.AdjustQuantity,
				Type:           inventorydomain.EInventoryTransType(item.AdjustType),
				RefID:          savedHeader.ID,
				RefCode:        val.DerefStr(savedHeader.Code),
				// One idempotency key per line item so a retried request never
				// double-posts the ledger.
				TransactionID: fmt.Sprintf("adjust:%s:%d", savedHeader.ID, item.Seq),
			})
			if err != nil {
				return err
			}
		}

		savedHeader.Items = savedItems
		result = domain.ToOutput(savedHeader)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
