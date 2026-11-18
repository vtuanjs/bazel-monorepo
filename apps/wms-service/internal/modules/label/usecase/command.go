package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *Command) CreateLabel(ctx context.Context, in domain.CreateLabelInput) (*domain.LabelOutput, error) {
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

func (c *Command) UpdateLabel(ctx context.Context, in domain.UpdateLabelInput) (*domain.LabelOutput, error) {
	result, err := c.repo.RetryUpdateLabel(ctx, in.ID, in.OrgID, func(l *domain.Label) error {
		l.Update(in)
		l.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}

func (c *Command) DeleteLabel(ctx context.Context, in domain.DeleteLabelInput) error {
	_, err := c.repo.RetryUpdateLabel(ctx, in.ID, in.OrgID, func(l *domain.Label) error {
		l.SoftDelete()
		l.MarkUpdated(cserver.UserIDFromCtx(ctx))
		return nil
	})
	return err
}
