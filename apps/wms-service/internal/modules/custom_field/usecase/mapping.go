package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// CreateCustomFieldMapping attaches a definition to an entity and appends it to
// the end of that entity's display order: the current tail gains it as `next`,
// or it becomes the head when the list was empty.
func (c *Command) CreateCustomFieldMapping(ctx context.Context, in domain.CreateCustomFieldMappingInput) (*domain.CustomFieldMappingOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	var result *domain.CustomFieldMapping
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		row, err := c.q.GetCustomFieldByID(txCtx, c.getDB(txCtx), customfielddb.GetCustomFieldByIDParams{
			ID:    in.CustomFieldID,
			OrgID: in.OrgID,
		})
		if err != nil {
			return err
		}
		if row == nil {
			return errs.NewNotFoundError("CUSTOM_FIELD_NOT_FOUND", "custom field not found", nil)
		}

		m, err := domain.NewCustomFieldMapping(in.OrgID, in, customFieldRowToDomain(*row), actorID)
		if err != nil {
			return err
		}

		// The tail lookup runs before the insert, so the new row (whose `next`
		// is also NULL) cannot be mistaken for the existing tail.
		tail, err := c.findMappingTail(txCtx, &m)
		if err != nil {
			return err
		}
		m.AppendAfter(tail)

		saved, err := c.mappingRepo.InsertCustomFieldMapping(txCtx, &m)
		if err != nil {
			return err
		}

		if tail != nil {
			edits := newListEdits()
			edits.setNext(tail.ID, &saved.ID)
			if _, err := c.applyListEdits(txCtx, in.OrgID, actorID, edits); err != nil {
				return err
			}
		}

		result = saved
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToCustomFieldMappingOutput(result), nil
}

// UpdateCustomFieldMapping changes display rules only. The entity, the mapping
// type and the referenced definition are immutable — legacy marked them
// @IsSkip on the update DTO — and the list position is moved by
// ResortCustomFieldMapping, never here.
func (c *Command) UpdateCustomFieldMapping(ctx context.Context, in domain.UpdateCustomFieldMappingInput) (*domain.CustomFieldMappingOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	result, err := c.mappingRepo.RetryUpdateCustomFieldMapping(ctx, in.ID, in.OrgID, func(m *domain.CustomFieldMapping) error {
		if err := m.UpdateDisplayRules(in.DisplayRules); err != nil {
			return err
		}
		m.MarkUpdated(actorID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToCustomFieldMappingOutput(result), nil
}

func (c *Command) DeleteCustomFieldMapping(ctx context.Context, in domain.DeleteCustomFieldMappingInput) error {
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
func (c *Command) deleteMapping(ctx context.Context, id, orgID, actorID string) error {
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
		m.SoftDelete()
		m.MarkUpdated(actorID)
		return nil
	})
	return err
}
