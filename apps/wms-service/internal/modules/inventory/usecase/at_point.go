package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	invdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository/db"
)

// AtPoint returns current on-hand for each requested item with a per-location
// breakdown, reconstructed from the ledger (sum of signed deltas per location).
func (q *Query) AtPoint(ctx context.Context, orgID string, items []domain.ItemRefInput) ([]domain.InventoryAtPointOutput, error) {
	db := q.getDB(ctx)
	out := make([]domain.InventoryAtPointOutput, 0, len(items))
	for _, it := range items {
		rows, err := q.q.SumTransByLocation(ctx, db, invdb.SumTransByLocationParams{
			OrgID:       orgID,
			ItemCode:    it.No,
			PackageHuID: it.PackageHUID,
		})
		if err != nil {
			return nil, err
		}
		res := domain.InventoryAtPointOutput{No: it.No, PackageHUID: it.PackageHUID}
		res.Locations = make([]domain.LocationBreakdownOutput, len(rows))
		for i, row := range rows {
			b := sumRowToBreakdown(row)
			res.Locations[i] = b
			res.Quantity += b.Quantity
		}
		out = append(out, res)
	}
	return out, nil
}
