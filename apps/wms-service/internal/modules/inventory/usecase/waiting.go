package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
)

// WaitingImport returns the quantity of each item awaiting put-away (sum of
// incomplete receipt notes).
//
// TODO(wms-3.2): sum incomplete receipts once the receipt_note module lands.
// Until then there are no receipt documents, so every item's pending-import is 0.
func (q *Query) WaitingImport(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryWaitingOutput, error) {
	out := make([]domain.InventoryWaitingOutput, len(items))
	for i, it := range items {
		out[i] = domain.InventoryWaitingOutput{No: it.No, PackageHUID: it.PackageHUID}
	}
	return out, nil
}

// WaitingExport returns the quantity of each item awaiting outbound (sum of
// incomplete outbound orders).
//
// TODO(wms-4.1): sum incomplete outbound orders once the outbound_order module
// lands. Until then there are no outbound documents, so every item's pending-export is 0.
func (q *Query) WaitingExport(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryWaitingOutput, error) {
	out := make([]domain.InventoryWaitingOutput, len(items))
	for i, it := range items {
		out[i] = domain.InventoryWaitingOutput{No: it.No, PackageHUID: it.PackageHUID}
	}
	return out, nil
}
