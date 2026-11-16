package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *Query) GetPartner(ctx context.Context, id, orgID string) (*domain.PartnerOutput, error) {
	row, err := q.q.GetPartnerByID(ctx, q.getDB(ctx), partnerdb.GetPartnerByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("PARTNER_NOT_FOUND", "partner not found", nil)
	}
	out := rowToOutput(*row)

	attachments, err := q.attachmentRepo.ListAttachments(ctx, q.getDB(ctx), orgID, id, attachmentRefType)
	if err != nil {
		return nil, err
	}
	out.Attachments = attachments
	return out, nil
}

func (q *Query) ListPartners(ctx context.Context, in domain.ListPartnersInput) ([]domain.PartnerOutput, int32, error) {
	db := q.getDB(ctx)

	total, err := q.q.CountPartners(ctx, db, partnerdb.CountPartnersParams{OrgID: in.OrgID})
	if err != nil {
		return nil, 0, err
	}

	rows, err := q.q.ListPartners(ctx, db, partnerdb.ListPartnersParams{
		OrgID: in.OrgID,
		Lmt:   in.Limit,
		Off:   in.Offset,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]domain.PartnerOutput, len(rows))
	for i, row := range rows {
		out[i] = listRowToOutput(row)
	}
	return out, int32(total), nil
}

func rowToOutput(row partnerdb.Partner) *domain.PartnerOutput {
	return &domain.PartnerOutput{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		PartnerType: domain.PartnerType(row.PartnerType),
		Phone:       val.DerefStr(row.Phone),
		Email:       val.DerefStr(row.Email),
		Address:     val.DerefStr(row.Address),
		TaxCode:     val.DerefStr(row.TaxCode),
		Remark:      val.DerefStr(row.Remark),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func listRowToOutput(row partnerdb.Partner) domain.PartnerOutput {
	return domain.PartnerOutput{
		ID:          row.ID,
		OrgID:       row.OrgID,
		Name:        row.Name,
		Code:        row.Code,
		PartnerType: domain.PartnerType(row.PartnerType),
		Phone:       val.DerefStr(row.Phone),
		Email:       val.DerefStr(row.Email),
		Address:     val.DerefStr(row.Address),
		TaxCode:     val.DerefStr(row.TaxCode),
		Remark:      val.DerefStr(row.Remark),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}
