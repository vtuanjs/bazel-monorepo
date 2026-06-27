package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (c *Command) CreateChecking(ctx context.Context, in domain.CreateCheckingInput) (*domain.CheckingOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "CHK")
	if err != nil {
		return nil, err
	}

	ch := domain.NewChecking(in.OrgID, code)
	ch.CreatedByID = actorID
	ch.UpdatedByID = actorID
	ch.VehiclePlate = val.PtrStr(in.VehiclePlate)
	ch.DriverName = val.PtrStr(in.DriverName)
	ch.DriverPhone = val.PtrStr(in.DriverPhone)
	ch.DriverIDNo = val.PtrStr(in.DriverIDNo)
	ch.ScheduledAt = in.ScheduledAt
	ch.Remark = val.PtrStr(in.Remark)

	saved, err := c.repo.InsertChecking(ctx, &ch)
	if err != nil {
		return nil, err
	}

	out := domain.ToOutput(saved)
	if len(in.Attachments) > 0 {
		attachments, err := c.attach.ReplaceAttachments(ctx, in.OrgID, saved.ID, "CHECKING", in.Attachments)
		if err != nil {
			return nil, err
		}
		out.Attachments = attachments
	}
	return out, nil
}
