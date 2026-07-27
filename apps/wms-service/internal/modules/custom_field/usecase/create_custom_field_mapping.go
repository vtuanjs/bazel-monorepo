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
func (c *command) CreateCustomFieldMapping(ctx context.Context, in domain.CreateCustomFieldMappingInput) (*domain.CustomFieldMappingOutput, error) {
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
		m.IsHead = tail == nil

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
