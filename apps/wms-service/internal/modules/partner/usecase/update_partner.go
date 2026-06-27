package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *Command) UpdatePartner(ctx context.Context, in domain.UpdatePartnerInput) (*domain.PartnerOutput, error) {
	var result *domain.PartnerOutput
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		updated, err := c.repo.RetryUpdatePartner(txCtx, in.ID, in.OrgID, func(p *domain.Partner) error {
			p.Name = in.Name
			p.PartnerType = in.PartnerType
			p.Phone = in.Phone
			p.Email = in.Email
			p.Address = in.Address
			p.TaxCode = in.TaxCode
			p.Remark = in.Remark
			p.UpdatedByID = cserver.UserIDFromCtx(ctx)
			return nil
		})
		if err != nil {
			return err
		}
		result = domain.ToOutput(updated)

		db := c.getDB(txCtx)
		items := toAttachmentInputs(in.Attachments)
		if _, err := c.attachmentRepo.ReplaceAttachments(txCtx, db, in.OrgID, in.ID, "PARTNER", items); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
