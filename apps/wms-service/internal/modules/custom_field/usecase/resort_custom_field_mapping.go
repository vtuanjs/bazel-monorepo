package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// ResortCustomFieldMapping moves a mapping so it sits immediately before
// `in.Next` in its entity's display order; an empty `in.Next` moves it to the
// tail. That is the drag-and-drop contract the legacy re-sorting endpoint
// exposed: the client names the node the dragged one should now precede.
//
// Legacy spelled this out as eight hand-written branches (head→last,
// head→middle, last→head, last→middle, middle→middle, middle→last,
// middle→head, plus a head→second "swap" that was unreachable because the
// no-op guard above it already returned). All eight are the same two steps —
// unlink the node, then splice it in ahead of the target — so that is what runs
// here. The unreachable swap branch is deliberately not reproduced: it was the
// one branch whose result disagreed with the insert-before contract, and no
// caller could ever have hit it.
func (c *command) ResortCustomFieldMapping(ctx context.Context, in domain.ResortCustomFieldMappingInput) (*domain.CustomFieldMappingOutput, error) {
	actorID := cserver.UserIDFromCtx(ctx)

	var result *domain.CustomFieldMapping
	err := transaction.WithTx(ctx, c.db, func(txCtx context.Context) error {
		current, err := c.mappingRepo.GetCustomFieldMappingByID(txCtx, in.ID, in.OrgID)
		if err != nil {
			return err
		}

		// Already in place — nothing to rewrite.
		if sameTarget(current.Next, in.Next) {
			result = current
			return nil
		}

		target, err := c.resolveResortTarget(txCtx, current, in.Next)
		if err != nil {
			return err
		}

		edits := newListEdits()
		if err := c.unlinkEdits(txCtx, current, edits); err != nil {
			return err
		}
		if err := c.spliceEdits(txCtx, current, target, edits); err != nil {
			return err
		}

		updated, err := c.applyListEdits(txCtx, in.OrgID, actorID, edits)
		if err != nil {
			return err
		}
		result = updated[current.ID]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return domain.ToCustomFieldMappingOutput(result), nil
}

// spliceEdits records the rewrites that put current immediately before target.
// A nil target means "append to the tail".
func (c *command) spliceEdits(ctx context.Context, current, target *domain.CustomFieldMapping, edits *listEdits) error {
	if target == nil {
		tail, err := c.findMappingTail(ctx, current)
		if err != nil {
			return err
		}
		if tail != nil {
			edits.setNext(tail.ID, &current.ID)
		}
		edits.setNext(current.ID, nil)
		// With no other tail, current is the list's only node and stays head.
		edits.setHead(current.ID, tail == nil)
		return nil
	}

	if target.IsHead {
		edits.setHead(target.ID, false)
		edits.setNext(current.ID, &target.ID)
		edits.setHead(current.ID, true)
		return nil
	}

	prev, err := c.findMappingByNext(ctx, current, target.ID)
	if err != nil {
		return err
	}
	if prev != nil {
		edits.setNext(prev.ID, &current.ID)
	}
	edits.setNext(current.ID, &target.ID)
	edits.setHead(current.ID, false)
	return nil
}

// resolveResortTarget loads the node current should be placed before, and
// rejects targets that are not part of the same list. nil means "the tail".
func (c *command) resolveResortTarget(ctx context.Context, current *domain.CustomFieldMapping, nextID string) (*domain.CustomFieldMapping, error) {
	if nextID == "" {
		return nil, nil
	}
	if nextID == current.ID {
		return nil, errs.NewValidationError("CUSTOM_FIELD_MAPPING_INVALID_TARGET", "a mapping cannot be moved before itself", nil)
	}

	row, err := c.q.GetCustomFieldMappingByID(ctx, c.getDB(ctx), customfielddb.GetCustomFieldMappingByIDParams{
		ID:    nextID,
		OrgID: current.OrgID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("CUSTOM_FIELD_MAPPING_NOT_FOUND", "the mapping to sort before was not found", nil)
	}

	target := mappingRowToDomain(*row)
	// Each (entity, mapping type) pair owns its own list; splicing across two
	// of them would corrupt both.
	if target.Entity != current.Entity || target.Type != current.Type {
		return nil, errs.NewValidationError(
			"CUSTOM_FIELD_MAPPING_INVALID_TARGET",
			"the mapping to sort before belongs to a different entity or mapping type",
			nil,
		)
	}
	return &target, nil
}

// sameTarget reports whether the stored successor already equals the requested
// one, treating NULL and the empty string as the same "no successor".
func sameTarget(stored *string, requested string) bool {
	if stored == nil {
		return requested == ""
	}
	return *stored == requested
}
