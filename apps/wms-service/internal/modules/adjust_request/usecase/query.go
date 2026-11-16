package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *query) GetAdjustRequest(ctx context.Context, id, orgID string) (*domain.AdjustRequestOutput, error) {
	db := q.getDB(ctx)

	row, err := q.q.GetAdjustRequestByID(ctx, db, adjustdb.GetAdjustRequestByIDParams{ID: id, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ADJUST_REQUEST_NOT_FOUND", "adjust request not found", nil)
	}

	itemRows, err := q.q.ListAdjustRequestItemsByParent(ctx, db, adjustdb.ListAdjustRequestItemsByParentParams{
		OrgID:           orgID,
		AdjustRequestID: id,
	})
	if err != nil {
		return nil, err
	}

	return headerRowToOutput(*row, itemRows), nil
}

func (q *query) ListAdjustRequests(ctx context.Context, in domain.ListAdjustRequestsInput) ([]domain.AdjustRequestOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountAdjustRequests(ctx, db, adjustdb.CountAdjustRequestsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListAdjustRequests(ctx, db, adjustdb.ListAdjustRequestsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.AdjustRequestOutput, len(rows))
	for i, row := range rows {
		itemRows, err := q.q.ListAdjustRequestItemsByParent(ctx, db, adjustdb.ListAdjustRequestItemsByParentParams{
			OrgID:           in.OrgID,
			AdjustRequestID: row.ID,
		})
		if err != nil {
			return nil, 0, err
		}
		out[i] = *headerRowToOutput(row, itemRows)
	}
	return out, int32(total), nil
}

func headerRowToOutput(row adjustdb.AdjustRequest, itemRows []adjustdb.AdjustRequestItem) *domain.AdjustRequestOutput {
	items := make([]domain.AdjustRequestItemOutput, len(itemRows))
	for i, ir := range itemRows {
		items[i] = itemRowToOutput(ir)
	}
	return &domain.AdjustRequestOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Code:      val.DerefStr(row.Code),
		Remark:    val.DerefStr(row.Remark),
		Items:     items,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func itemRowToOutput(row adjustdb.AdjustRequestItem) domain.AdjustRequestItemOutput {
	var systemQty, cbm, finalQty float64
	if row.SystemQuantity != nil {
		systemQty = row.SystemQuantity.InexactFloat64()
	}
	if row.Cbm != nil {
		cbm = row.Cbm.InexactFloat64()
	}
	if row.FinalQuantity != nil {
		finalQty = row.FinalQuantity.InexactFloat64()
	}
	return domain.AdjustRequestItemOutput{
		ID:               row.ID,
		OrgID:            row.OrgID,
		AdjustRequestID:  row.AdjustRequestID,
		Seq:              row.Seq,
		Code:             row.Code,
		Name:             val.DerefStr(row.Name),
		SKU:              val.DerefStr(row.Sku),
		PackageHU:        row.PackageHu,
		Location:         row.Location,
		SystemQuantity:   systemQty,
		CBM:              cbm,
		AdjustType:       string(row.AdjustType),
		AdjustQuantity:   row.AdjustQuantity.InexactFloat64(),
		FinalQuantity:    finalQty,
		Reason:           string(row.Reason),
		Remark:           val.DerefStr(row.Remark),
		AdjustExpiryDate: row.AdjustExpiryDate,
		InventoryID:      row.InventoryID,
	}
}
