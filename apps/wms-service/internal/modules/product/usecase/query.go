package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *query) GetProductGroup(ctx context.Context, id, orgID string) (*domain.ProductGroupOutput, error) {
	row, err := q.q.GetProductGroupByID(ctx, q.getDB(ctx), productdb.GetProductGroupByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PRODUCT_GROUP_NOT_FOUND", "product group not found", nil)
	}
	return pgRowToOutput(*row), nil
}

func (q *query) ListProductGroups(ctx context.Context, in domain.ListProductGroupsInput) ([]domain.ProductGroupOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountProductGroups(ctx, db, productdb.CountProductGroupsParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListProductGroups(ctx, db, productdb.ListProductGroupsParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.ProductGroupOutput, len(rows))
	for i, row := range rows {
		out[i] = pgListRowToOutput(row)
	}
	return out, int32(total), nil
}

func pgRowToOutput(row productdb.ProductGroup) *domain.ProductGroupOutput {
	return &domain.ProductGroupOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func pgListRowToOutput(row productdb.ProductGroup) domain.ProductGroupOutput {
	return domain.ProductGroupOutput{
		ID:        row.ID,
		OrgID:     row.OrgID,
		Name:      row.Name,
		Code:      row.Code,
		Remark:    val.DerefStr(row.Remark),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
