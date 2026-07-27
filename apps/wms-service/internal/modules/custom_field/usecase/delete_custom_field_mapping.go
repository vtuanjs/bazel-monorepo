package usecase

import (
	"context"
	"time"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

func (c *command) DeleteCustomFieldMapping(ctx context.Context, in domain.DeleteCustomFieldMappingInput) error {
	actorID := cserver.UserIDFromCtx(ctx)

	return transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		return c.deleteMapping(txCtx, in.ID, in.OrgID, actorID)
	})
}

// deleteMapping closes the gap the removed node leaves in the display order and
// then soft-deletes it. Shared with DeleteCustomField, which cascades over
// every mapping of a definition — it reloads each node rather than reusing a
// snapshot, because deleting one mapping rewrites its neighbours' pointers.
//
// Callers must already hold a transaction: the relink and the delete have to
// commit together or the list is left broken.
func (c *command) deleteMapping(ctx context.Context, id, orgID, actorID string) error {
	m, err := c.mappingRepo.GetCustomFieldMappingByID(ctx, id, orgID)
	if err != nil {
		return err
	}

	edits := newListEdits()
	if err := c.unlinkEdits(ctx, m, edits); err != nil {
		return err
	}
	if _, err := c.applyListEdits(ctx, orgID, actorID, edits); err != nil {
		return err
	}

	_, err = c.mappingRepo.RetryUpdateCustomFieldMapping(ctx, id, orgID, func(m *domain.CustomFieldMapping) error {
		m.IsHead = false
		m.Next = nil
		now := time.Now().UTC()
		m.DeletedAt = &now
		m.UpdatedByID = &actorID
		return nil
	})
	return err
}
