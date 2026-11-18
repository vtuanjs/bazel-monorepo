package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *Command) CreateCustomField(ctx context.Context, in domain.CreateCustomFieldInput) (*domain.CustomFieldOutput, error) {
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

// UpdateCustomField rewrites a SELECT field's option list (see
// domain.CustomField.UpdateOptions for the SELECT-only rule).
//
// The denormalised copy every mapping keeps of this definition is refreshed in
// the same transaction. In the legacy services that refresh was a
// CUSTOM_FIELD_MAPPING_UPDATE broker round-trip that could silently fail and
// leave mappings serving stale options.
func (c *Command) UpdateCustomField(ctx context.Context, in domain.UpdateCustomFieldInput) (*domain.CustomFieldOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	var result *domain.CustomField
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		updated, err := c.repo.RetryUpdateCustomField(txCtx, in.ID, in.OrgID, func(f *domain.CustomField) error {
			if err := f.UpdateOptions(in.ExtraData); err != nil {
				return err
			}
			f.MarkUpdated(actorID)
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

// DeleteCustomField soft-deletes the definition and every mapping that
// references it, relinking each mapping's display order as it goes.
//
// Legacy fanned this out over a CUSTOM_FIELD_MAPPING_DELETE broker message, so
// a failure mid-way left the field gone and its mappings pointing at nothing.
// Here the whole cascade is one transaction.
func (c *Command) DeleteCustomField(ctx context.Context, in domain.DeleteCustomFieldInput) error {
	actorID := cserver.UserIDFromCtx(ctx)

	return transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		rows, err := c.q.ListCustomFieldMappingsByCustomField(txCtx, c.getDB(txCtx), customfielddb.ListCustomFieldMappingsByCustomFieldParams{
			OrgID:         in.OrgID,
			CustomFieldID: in.ID,
		})
		if err != nil {
			return err
		}

		// deleteMapping reloads each node: removing one mapping rewrites its
		// neighbours' pointers, so this snapshot goes stale as the loop runs.
		for i := range rows {
			if err := c.deleteMapping(txCtx, rows[i].ID, in.OrgID, actorID); err != nil {
				return err
			}
		}

		_, err = c.repo.RetryUpdateCustomField(txCtx, in.ID, in.OrgID, func(f *domain.CustomField) error {
			f.SoftDelete()
			f.MarkUpdated(actorID)
			return nil
		})
		return err
	})
}
