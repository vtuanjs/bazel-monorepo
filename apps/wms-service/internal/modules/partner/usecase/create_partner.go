package usecase

import (
	"context"

	attachmentsdomain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/domain"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *Command) CreatePartner(ctx context.Context, in domain.CreatePartnerInput) (*domain.PartnerOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "PTN")
	if err != nil {
		return nil, err
	}

	p := domain.NewPartner(in, code, actorID)

	var result *domain.PartnerOutput
	err = transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		saved, err := c.repo.InsertPartner(txCtx, &p)
		if err != nil {
			return err
		}
		result = domain.ToOutput(saved)

		if len(in.Attachments) > 0 {
			db := c.getDB(txCtx)
			items := toAttachmentInputs(in.Attachments)
			if _, err := c.attachmentRepo.ReplaceAttachments(txCtx, db, in.OrgID, saved.ID, "PARTNER", items); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func toAttachmentInputs(items []domain.AttachmentItemInput) []attachmentsdomain.AttachmentInput {
	out := make([]attachmentsdomain.AttachmentInput, len(items))
	for i, item := range items {
		out[i] = attachmentsdomain.AttachmentInput{
			URL:      item.URL,
			Name:     item.Name,
			FileType: item.FileType,
			Size:     item.Size,
		}
	}
	return out
}
