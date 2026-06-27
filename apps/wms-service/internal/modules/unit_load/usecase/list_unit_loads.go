package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	uldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository/db"
)

// List returns a paginated list of unit loads and the total count.
func (q *Query) List(ctx context.Context, input domain.ListUnitLoadsInput) ([]domain.UnitLoadOutput, int32, error) {
	db := q.getDB(ctx)

	page := input.Page
	if page < 1 {
		page = 1
	}
	limit := input.Limit
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	var dbStatus *uldb.UnitLoadStatus
	if input.Status != nil {
		s := uldb.UnitLoadStatus(*input.Status)
		dbStatus = &s
	}

	rows, err := q.q.ListUnitLoads(ctx, db, uldb.ListUnitLoadsParams{
		OrgID:     input.OrgID,
		Search:    input.Search,
		Status:    dbStatus,
		OffsetVal: offset,
		LimitVal:  limit,
	})
	if err != nil {
		return nil, 0, err
	}

	count, err := q.q.CountUnitLoads(ctx, db, uldb.CountUnitLoadsParams{
		OrgID:  input.OrgID,
		Search: input.Search,
		Status: dbStatus,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.UnitLoadOutput, len(rows))
	for i, r := range rows {
		out[i] = listRowToOutput(r)
	}
	return out, int32(count), nil
}
