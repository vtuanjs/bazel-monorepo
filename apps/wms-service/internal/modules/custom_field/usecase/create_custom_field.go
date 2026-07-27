package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func (c *command) CreateCustomField(ctx context.Context, in domain.CreateCustomFieldInput) (*domain.CustomFieldOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	f, err := domain.NewCustomField(in.OrgID, in, actorID)
	if err != nil {
		return nil, err
	}

	// The (org, type, lower(name)) unique index is the duplicate guard the
	// legacy pre-read approximated; the repo maps its violation to a duplicate.
	saved, err := c.repo.InsertCustomField(ctx, &f)
	if err != nil {
		return nil, err
	}
	return domain.ToCustomFieldOutput(saved), nil
}
