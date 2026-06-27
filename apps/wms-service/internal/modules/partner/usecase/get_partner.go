package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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
	return rowToOutput(*row), nil
}
