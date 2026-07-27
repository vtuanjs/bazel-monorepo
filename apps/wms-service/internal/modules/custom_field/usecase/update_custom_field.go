package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// UpdateCustomField rewrites a SELECT field's option list.
//
// Only SELECT fields are editable — the legacy update command rejected every
// other type outright, because changing e.g. a NUMBER field's min/max after
// documents already carry values would invalidate them.
//
// The denormalised copy every mapping keeps of this definition is refreshed in
// the same transaction. In the legacy services that refresh was a
// CUSTOM_FIELD_MAPPING_UPDATE broker round-trip that could silently fail and
// leave mappings serving stale options.
func (c *command) UpdateCustomField(ctx context.Context, in domain.UpdateCustomFieldInput) (*domain.CustomFieldOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	var result *domain.CustomField
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		updated, err := c.repo.RetryUpdateCustomField(txCtx, in.ID, in.OrgID, func(f *domain.CustomField) error {
			if f.Type != domain.FieldTypeSelect {
				return errs.NewValidationError(
					"CUSTOM_FIELD_NOT_EDITABLE",
					"only SELECT custom fields can be updated",
					nil,
				)
			}
			if err := domain.ValidateExtraData(f.Type, in.ExtraData); err != nil {
				return err
			}
			f.ExtraData = in.ExtraData
			f.UpdatedByID = &actorID
			return nil
		})
		if err != nil {
			return err
		}

		if err := c.mappingRepo.SyncCustomFieldSnapshot(txCtx, domain.SyncCustomFieldSnapshotInput{
			OrgID:         updated.OrgID,
			CustomFieldID: updated.ID,
			Name:          updated.Name,
			Type:          updated.Type,
			ExtraData:     updated.ExtraData,
			ActorID:       actorID,
		}); err != nil {
			return err
		}

		result = updated
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToCustomFieldOutput(result), nil
}
