package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// DeleteCustomField soft-deletes the definition and every mapping that
// references it, relinking each mapping's display order as it goes.
//
// Legacy fanned this out over a CUSTOM_FIELD_MAPPING_DELETE broker message, so
// a failure mid-way left the field gone and its mappings pointing at nothing.
// Here the whole cascade is one transaction.
func (c *command) DeleteCustomField(ctx context.Context, in domain.DeleteCustomFieldInput) error {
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
			now := time.Now().UTC()
			f.DeletedAt = &now
			f.UpdatedByID = &actorID
			return nil
		})
		return err
	})
}
