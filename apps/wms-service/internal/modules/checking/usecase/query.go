package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetChecking(ctx context.Context, id, orgID string) (*domain.CheckingOutput, error) {
	row, err := q.q.GetCheckingByID(ctx, q.getDB(ctx), checkdb.GetCheckingByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CHECKING_NOT_FOUND", "checking not found", nil)
	}
	return rowToOutput(*row), nil
}

func (q *Query) ListCheckings(ctx context.Context, in domain.ListCheckingsInput) ([]domain.CheckingOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountCheckings(ctx, db, checkdb.CountCheckingsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListCheckings(ctx, db, checkdb.ListCheckingsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.CheckingOutput, len(rows))
	for i, row := range rows {
		out[i] = listRowToOutput(row)
	}
	return out, int32(total), nil
}

func rowToOutput(row checkdb.Checking) *domain.CheckingOutput {
	return &domain.CheckingOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Code:         row.Code,
		Status:       domain.CheckingStatus(row.Status),
		VehiclePlate: val.DerefStr(row.VehiclePlate),
		DriverName:   val.DerefStr(row.DriverName),
		DriverPhone:  val.DerefStr(row.DriverPhone),
		DriverIDNo:   val.DerefStr(row.DriverIDNo),
		ScheduledAt:  row.ScheduledAt,
		CheckedAt:    row.CheckedAt,
		Remark:       val.DerefStr(row.Remark),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func listRowToOutput(row checkdb.Checking) domain.CheckingOutput {
	return domain.CheckingOutput{
		ID:           row.ID,
		OrgID:        row.OrgID,
		Code:         row.Code,
		Status:       domain.CheckingStatus(row.Status),
		VehiclePlate: val.DerefStr(row.VehiclePlate),
		DriverName:   val.DerefStr(row.DriverName),
		DriverPhone:  val.DerefStr(row.DriverPhone),
		DriverIDNo:   val.DerefStr(row.DriverIDNo),
		ScheduledAt:  row.ScheduledAt,
		CheckedAt:    row.CheckedAt,
		Remark:       val.DerefStr(row.Remark),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}
