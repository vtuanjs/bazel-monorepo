package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) UpdateLabel(ctx context.Context, in domain.UpdateLabelInput) (*domain.LabelOutput, error) {
	result, err := c.repo.RetryUpdateLabel(ctx, in.ID, in.OrgID, func(l *domain.Label) error {
		l.Name = in.Name
		l.Color = in.Color
		l.Remark = in.Remark
		actorID := cserver.UserIDFromCtx(ctx)
		l.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToOutput(result), nil
}
