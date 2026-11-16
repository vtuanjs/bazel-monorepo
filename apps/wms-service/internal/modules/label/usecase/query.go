package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetLabel(ctx context.Context, id, orgID string) (*domain.LabelOutput, error) {
	row, err := q.q.GetLabelByID(ctx, q.getDB(ctx), labeldb.GetLabelByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("LABEL_NOT_FOUND", "label not found", nil)
	}
	return rowToOutput(*row), nil
}

func (q *Query) ListLabels(ctx context.Context, in domain.ListLabelsInput) ([]domain.LabelOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountLabels(ctx, db, labeldb.CountLabelsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListLabels(ctx, db, labeldb.ListLabelsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.LabelOutput, len(rows))
	for i, row := range rows {
		out[i] = listRowToOutput(row)
	}
	return out, int32(total), nil
}

func rowToOutput(row labeldb.Label) *domain.LabelOutput {
	return &domain.LabelOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Color:     val.DerefStr(row.Color),
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func listRowToOutput(row labeldb.Label) domain.LabelOutput {
	return domain.LabelOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Color:     val.DerefStr(row.Color),
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
