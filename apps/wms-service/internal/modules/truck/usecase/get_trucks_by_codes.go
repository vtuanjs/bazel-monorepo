package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/domain"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
)

// GetTrucksByCodes resolves trucks by business code (legacy GetTrucksByNoQuery,
// a mediator query used by the TMS import flow). Only ACTIVATED trucks match.
// An empty code list short-circuits — the query would otherwise scan the org.
func (q *query) GetTrucksByCodes(ctx context.Context, orgID string, codes []string) ([]domain.TruckOutput, error) {
	if len(codes) == 0 {
		return nil, nil
	}

	rows, err := q.q.GetTrucksByCodes(ctx, q.getDB(ctx), truckdb.GetTrucksByCodesParams{
		OrgID: orgID,
		Codes: codes,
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
