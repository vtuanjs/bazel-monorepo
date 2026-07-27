package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
)

// AllTrucks is the unpaged list. Matching legacy `listNoPaging`, it applies only
// the cheap equality filters — the capacity and date-range filters are
// list-only.
func (q *query) AllTrucks(ctx context.Context, in domain.AllTrucksInput) ([]domain.TruckOutput, error) {
	db := q.getDB(ctx)

	f := toDBFilter(in.Filter)

	rows, err := q.q.AllTrucks(ctx, db, truckdb.AllTrucksParams{
		OrgID:       in.OrgID,
		TruckType:   f.truckType,
		TruckTypes:  f.truckTypes,
		TrailerType: f.trailerType,
		Status:      f.status,
		IgnoreIds:   f.ignoreIDs,
		Search:      optionalStr(in.Search),
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.TruckOutput, len(rows))
	for i, row := range rows {
		out[i] = rowToOutput(row)
	}
	return out, nil
}
