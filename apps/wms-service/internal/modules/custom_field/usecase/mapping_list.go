package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
)

// Display order is a singly-linked list per (org, entity, mapping type): one
// row carries is_head, and every row's `next` names its successor (NULL on the
// tail). This file holds the primitives every list mutation shares.
//
// A single reorder rewrites up to four rows and can touch the same row twice
// (e.g. the node after an old head both becomes the head and gains a new
// successor), so edits are accumulated per node and flushed once.

// listEdit is a pending rewrite of one node's list pointers. A nil isHead means
// "leave is_head alone"; setNext distinguishes "set next to NULL" from "leave
// next alone".
type listEdit struct {
	id      string
	isHead  *bool
	next    *string
	setNext bool
}

// listEdits accumulates listEdit values, merging repeated writes to one node
// and preserving the order in which nodes were first touched.
type listEdits struct {
	order []string
	byID  map[string]*listEdit
}

func newListEdits() *listEdits {
	return &listEdits{byID: map[string]*listEdit{}}
}

func (e *listEdits) at(id string) *listEdit {
	if edit, ok := e.byID[id]; ok {
		return edit
	}
	edit := &listEdit{id: id}
	e.byID[id] = edit
	e.order = append(e.order, id)
	return edit
}

func (e *listEdits) setHead(id string, isHead bool) {
	edit := e.at(id)
	edit.isHead = &isHead
}

func (e *listEdits) setNext(id string, next *string) {
	edit := e.at(id)
	edit.next = next
	edit.setNext = true
}

// apply flushes every accumulated edit through the write path and returns the
// resulting aggregates keyed by id.
func (c *command) applyListEdits(ctx context.Context, orgID, actorID string, edits *listEdits) (map[string]*domain.CustomFieldMapping, error) {
	results := make(map[string]*domain.CustomFieldMapping, len(edits.order))
	for _, id := range edits.order {
		edit := edits.byID[id]
		updated, err := c.mappingRepo.RetryUpdateCustomFieldMapping(ctx, id, orgID, func(m *domain.CustomFieldMapping) error {
			if edit.isHead != nil {
				m.IsHead = *edit.isHead
			}
			if edit.setNext {
				m.Next = edit.next
			}
			m.UpdatedByID = &actorID
			return nil
		})
		if err != nil {
			return nil, err
		}
		results[id] = updated
	}
	return results, nil
}

// unlinkEdits records the pointer rewrites that take m out of its list without
// touching m itself: the head moves on, or m's predecessor skips over it.
func (c *command) unlinkEdits(ctx context.Context, m *domain.CustomFieldMapping, edits *listEdits) error {
	if m.IsHead {
		if m.Next != nil {
			edits.setHead(*m.Next, true)
		}
		return nil
	}

	prev, err := c.findMappingByNext(ctx, m, m.ID)
	if err != nil {
		return err
	}
	if prev != nil {
		edits.setNext(prev.ID, m.Next)
	}
	return nil
}

// findMappingByNext returns the node whose `next` is id, within scope's list.
// nil means there is none (scope is the head, or the list is inconsistent).
func (c *command) findMappingByNext(ctx context.Context, scope *domain.CustomFieldMapping, id string) (*domain.CustomFieldMapping, error) {
	row, err := c.q.FindCustomFieldMappingByNext(ctx, c.getDB(ctx), customfielddb.FindCustomFieldMappingByNextParams{
		OrgID:  scope.OrgID,
		Entity: customfielddb.CustomFieldEntity(scope.Entity),
		Type:   customfielddb.CustomFieldMappingType(scope.Type),
		Next:   &id,
	})
	if err != nil || row == nil {
		return nil, err
	}
	found := mappingRowToDomain(*row)
	return &found, nil
}

// findMappingTail returns scope's list's last node, ignoring scope itself so a
// node being moved to the tail never links to itself. nil means scope is the
// only node in the list.
func (c *command) findMappingTail(ctx context.Context, scope *domain.CustomFieldMapping) (*domain.CustomFieldMapping, error) {
	row, err := c.q.FindCustomFieldMappingTail(ctx, c.getDB(ctx), customfielddb.FindCustomFieldMappingTailParams{
		OrgID:     scope.OrgID,
		Entity:    customfielddb.CustomFieldEntity(scope.Entity),
		Type:      customfielddb.CustomFieldMappingType(scope.Type),
		ExcludeID: scope.ID,
	})
	if err != nil || row == nil {
		return nil, err
	}
	found := mappingRowToDomain(*row)
	return &found, nil
}

// orderByList sorts rows into display order by walking the linked list from the
// head. Rows the walk never reaches — because a filter excluded a link, or the
// list is corrupt — are appended in creation order rather than dropped, which
// is what the legacy in-memory walk did. The `seen` set also bounds the walk,
// so a cycle terminates instead of hanging.
func orderByList(rows []customfielddb.CustomFieldMapping) []customfielddb.CustomFieldMapping {
	index := make(map[string]int, len(rows))
	head := -1
	for i := range rows {
		index[rows[i].ID] = i
		if rows[i].IsHead && head < 0 {
			head = i
		}
	}

	ordered := make([]customfielddb.CustomFieldMapping, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for i := head; i >= 0; {
		row := rows[i]
		if seen[row.ID] {
			break
		}
		seen[row.ID] = true
		ordered = append(ordered, row)

		if row.Next == nil {
			break
		}
		next, ok := index[*row.Next]
		if !ok {
			break
		}
		i = next
	}

	for i := range rows {
		if !seen[rows[i].ID] {
			ordered = append(ordered, rows[i])
		}
	}
	return ordered
}
