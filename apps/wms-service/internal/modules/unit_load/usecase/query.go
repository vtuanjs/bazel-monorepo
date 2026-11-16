package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	uldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// GetByID fetches a single unit load by its ID for the read path.
// It queries the DB directly (no repository interface) per the read-path convention.
func (q *Query) GetByID(ctx context.Context, id string) (*domain.UnitLoadOutput, error) {
	db := q.getDB(ctx)
	row, err := q.q.GetUnitLoadByID(ctx, db, uldb.GetUnitLoadByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("UNIT_LOAD_NOT_FOUND", "unit load not found", nil)
	}
	return getByIDRowToOutput(*row), nil
}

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

func itemsFromPtr(p *[]byte) []byte {
	if p == nil {
		return nil
	}
	return *p
}

func getByIDRowToOutput(row uldb.GetUnitLoadByIDRow) *domain.UnitLoadOutput {
	return &domain.UnitLoadOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      row.Code,
		Status:    domain.UnitLoadStatus(row.Status),
		Items:     itemsFromPtr(row.Items),
		Version:   row.Version,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func listRowToOutput(row uldb.ListUnitLoadsRow) domain.UnitLoadOutput {
	return domain.UnitLoadOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      row.Code,
		Status:    domain.UnitLoadStatus(row.Status),
		Items:     itemsFromPtr(row.Items),
		Version:   row.Version,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
