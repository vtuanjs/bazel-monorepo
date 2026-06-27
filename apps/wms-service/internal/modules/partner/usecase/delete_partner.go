package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) DeletePartner(ctx context.Context, in domain.DeletePartnerInput) error {
	_, err := c.repo.RetryUpdatePartner(ctx, in.ID, in.OrgID, func(p *domain.Partner) error {
		now := time.Now()
		p.DeletedAt = &now
		p.UpdatedByID = cserver.UserIDFromCtx(ctx)
		return nil
	})
	return err
}
