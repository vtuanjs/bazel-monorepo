package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateLabel(ctx context.Context, in domain.CreateLabelInput) (*domain.LabelOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)
	code, err := c.counter.NextCode(ctx, in.OrgID, "LBL")
	if err != nil {
		return nil, err
	}
	l := domain.NewLabel(in.OrgID, in.Name, code, in.Color, in.Remark, actorID)
	saved, err := c.repo.InsertLabel(ctx, &l)
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(saved), nil
}
