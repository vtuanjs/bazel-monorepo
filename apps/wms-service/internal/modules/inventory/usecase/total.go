package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
)

// Total returns, per requested item, the on-hand total (from the ledger) plus
// the quantity still awaiting import (put-away).
func (q *Query) Total(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryTotalOutput, error) {
	db := q.getDB(ctx)

	waiting, err := q.WaitingImport(ctx, orgID, items)
	if err != nil {
		return nil, err
	}
	waitingByKey := make(map[string]float64, len(waiting))
	for _, w := range waiting {
		waitingByKey[w.No+"::"+w.PackageHUID] = w.Quantity
	}

	out := make([]domain.InventoryTotalOutput, 0, len(items))
	for _, it := range items {
		onHand, err := q.q.SumTransTotal(ctx, db, invdb.SumTransTotalParams{
			OrgID:       orgID,
			ItemCode:    it.No,
			PackageHuID: it.PackageHUID,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, domain.InventoryTotalOutput{
			No:            it.No,
			PackageHUID:   it.PackageHUID,
			Quantity:      onHand.InexactFloat64(),
			WaitingImport: waitingByKey[it.No+"::"+it.PackageHUID],
		})
	}
	return out, nil
}
