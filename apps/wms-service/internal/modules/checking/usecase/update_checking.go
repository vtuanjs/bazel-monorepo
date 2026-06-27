package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *Command) UpdateChecking(ctx context.Context, in domain.UpdateCheckingInput) (*domain.CheckingOutput, error) {
	result, err := c.repo.RetryUpdateChecking(ctx, in.ID, in.OrgID, func(ch *domain.Checking) error {
		actorID := cserver.UserIDFromCtx(ctx)
		ch.Status = in.Status
		ch.VehiclePlate = val.PtrStr(in.VehiclePlate)
		ch.DriverName = val.PtrStr(in.DriverName)
		ch.DriverPhone = val.PtrStr(in.DriverPhone)
		ch.DriverIDNo = val.PtrStr(in.DriverIDNo)
		ch.ScheduledAt = in.ScheduledAt
		ch.CheckedAt = in.CheckedAt
		ch.Remark = val.PtrStr(in.Remark)
		ch.UpdatedByID = actorID
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := domain.ToOutput(result)
	if len(in.Attachments) > 0 {
		attachments, err := c.attach.ReplaceAttachments(ctx, in.OrgID, result.ID, "CHECKING", in.Attachments)
		if err != nil {
			return nil, err
		}
		out.Attachments = attachments
	}
	return out, nil
}
