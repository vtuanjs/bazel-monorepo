package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// UpdateCustomFieldMapping changes display rules only. The entity, the mapping
// type and the referenced definition are immutable — legacy marked them
// @IsSkip on the update DTO — and the list position is moved by
// ResortCustomFieldMapping, never here.
func (c *command) UpdateCustomFieldMapping(ctx context.Context, in domain.UpdateCustomFieldMappingInput) (*domain.CustomFieldMappingOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	result, err := c.mappingRepo.RetryUpdateCustomFieldMapping(ctx, in.ID, in.OrgID, func(m *domain.CustomFieldMapping) error {
		if err := m.ApplyDisplayRules(in.DisplayRules); err != nil {
			return err
		}
		m.UpdatedByID = &actorID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToCustomFieldMappingOutput(result), nil
}
