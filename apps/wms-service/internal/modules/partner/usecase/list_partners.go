package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
)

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
