package usecase

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	inventorydomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// CreateTransferRequest persists the transfer-request header and its line
// items, then emits one TRANSFER_OUT + TRANSFER_IN inventory_trans ledger pair
// per item — all inside a single (possibly ambient) transaction.
//
// TRANSFER_IN/TRANSFER_OUT are not in inventory's balance-mutating set
// (AllowIncreaseInventory only covers OUTBOUND_OUT/ADJUST_IN/ADJUST_OUT), so
// IncreaseInventory only writes the ledger row for each leg: a transfer moves
// stock between locations without changing the item's org-wide balance.
func (c *command) CreateTransferRequest(ctx context.Context, in domain.CreateTransferRequestInput) (*domain.TransferRequestOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	code, err := c.counter.NextCode(ctx, in.OrgID, "TRF")
	if err != nil {
		return nil, err
	}
	tr := domain.NewTransferRequest(in.OrgID, code, in.Remark, actorID)

	var result *domain.TransferRequestOutput
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		savedHeader, err := c.repo.InsertTransferRequest(txCtx, &tr)
		if err != nil {
			return err
		}

		items := make([]domain.TransferRequestItem, 0, len(in.Items))
		for i, itemIn := range in.Items {
			items = append(items, domain.NewTransferRequestItem(in.OrgID, savedHeader.ID, int32(i+1), itemIn, actorID))
		}

		savedItems, err := c.repo.InsertTransferRequestItems(txCtx, items)
		if err != nil {
			return err
		}

		for i := range savedItems {
			item := savedItems[i]
			qty := decimal.Zero
			if item.Quantity != nil {
				qty = *item.Quantity
			}

			fromLocationID, fromLocationCode := domain.ParseLocation(item.FromLocation)
			if _, err := c.inventory.IncreaseInventory(txCtx, inventorydomain.CreateInventoryTransInput{
				OrgID:         in.OrgID,
				InventoryID:   item.InventoryID,
				ItemCode:      val.DerefStr(item.ItemCode),
				ItemName:      val.DerefStr(item.Name),
				ItemPackageHU: item.PackageHU,
				Quantity:      qty,
				Type:          inventorydomain.TransTransferOut,
				LocationID:    fromLocationID,
				LocationCode:  fromLocationCode,
				RefID:         savedHeader.ID,
				RefCode:       val.DerefStr(savedHeader.Code),
				// One idempotency key per leg so a retried request never
				// double-posts the ledger.
				TransactionID: fmt.Sprintf("transfer:%s:%d:out", savedHeader.ID, item.Seq),
			}); err != nil {
				return err
			}

			toLocationID, toLocationCode := domain.ParseLocation(item.ToLocation)
			if _, err := c.inventory.IncreaseInventory(txCtx, inventorydomain.CreateInventoryTransInput{
				OrgID:         in.OrgID,
				InventoryID:   item.InventoryID,
				ItemCode:      val.DerefStr(item.ItemCode),
				ItemName:      val.DerefStr(item.Name),
				ItemPackageHU: item.PackageHU,
				Quantity:      qty,
				Type:          inventorydomain.TransTransferIn,
				LocationID:    toLocationID,
				LocationCode:  toLocationCode,
				RefID:         savedHeader.ID,
				RefCode:       val.DerefStr(savedHeader.Code),
				TransactionID: fmt.Sprintf("transfer:%s:%d:in", savedHeader.ID, item.Seq),
			}); err != nil {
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
