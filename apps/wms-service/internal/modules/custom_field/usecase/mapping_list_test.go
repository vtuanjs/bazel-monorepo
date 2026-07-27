package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
)

// node builds one row of a linked list; next "" means the tail.
func node(id string, isHead bool, next string) customfielddb.CustomFieldMapping {
	row := customfielddb.CustomFieldMapping{ID: id, IsHead: isHead}
	if next != "" {
		row.Next = &next
	}
	return row
}

func ids(rows []customfielddb.CustomFieldMapping) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

func TestOrderByList(t *testing.T) {
	t.Parallel()

	t.Run("return an empty slice for no rows", func(t *testing.T) {
		assert.Empty(t, orderByList(nil))
	})

	t.Run("walk the list from the head regardless of row order", func(t *testing.T) {
		// arrange — rows arrive in creation order, which is not display order
		rows := []customfielddb.CustomFieldMapping{
			node("C", false, ""),
			node("A", true, "B"),
			node("B", false, "C"),
		}
		// act
		got := orderByList(rows)
		// assert
		assert.Equal(t, []string{"A", "B", "C"}, ids(got))
	})

	t.Run("append rows the walk cannot reach rather than dropping them", func(t *testing.T) {
		// arrange — B's predecessor was filtered out, so B is unreachable
		rows := []customfielddb.CustomFieldMapping{
			node("A", true, "missing"),
			node("B", false, ""),
		}
		// act
		got := orderByList(rows)
		// assert
		assert.Equal(t, []string{"A", "B"}, ids(got))
	})

	t.Run("return every row in creation order when no head is present", func(t *testing.T) {
		// arrange
		rows := []customfielddb.CustomFieldMapping{node("B", false, "C"), node("C", false, "")}
		// act
		got := orderByList(rows)
		// assert
		assert.Equal(t, []string{"B", "C"}, ids(got))
	})

	t.Run("terminate on a cycle instead of looping forever", func(t *testing.T) {
		// arrange — A → B → A
		rows := []customfielddb.CustomFieldMapping{node("A", true, "B"), node("B", false, "A")}
		// act
		got := orderByList(rows)
		// assert
		assert.Equal(t, []string{"A", "B"}, ids(got))
	})
}

func TestListEdits(t *testing.T) {
	t.Parallel()

	t.Run("merge two writes to the same node into one edit", func(t *testing.T) {
		// arrange
		edits := newListEdits()
		next := "m-2"
		// act
		edits.setHead("m-1", true)
		edits.setNext("m-1", &next)
		// assert
		require.Len(t, edits.order, 1)
		edit := edits.byID["m-1"]
		assert.True(t, *edit.isHead)
		assert.Equal(t, "m-2", *edit.next)
	})

	t.Run("record a NULL successor distinctly from no change", func(t *testing.T) {
		// arrange
		edits := newListEdits()
		// act
		edits.setNext("m-1", nil)
		edits.setHead("m-2", false)
		// assert
		assert.True(t, edits.byID["m-1"].setNext)
		assert.Nil(t, edits.byID["m-1"].next)
		assert.False(t, edits.byID["m-2"].setNext)
	})

	t.Run("keep nodes in the order they were first touched", func(t *testing.T) {
		// arrange
		edits := newListEdits()
		// act
		edits.setHead("b", true)
		edits.setHead("a", false)
		edits.setNext("b", nil)
		// assert
		assert.Equal(t, []string{"b", "a"}, edits.order)
	})

	t.Run("let a later write win over an earlier one", func(t *testing.T) {
		// arrange
		edits := newListEdits()
		first, second := "x", "y"
		// act
		edits.setNext("m-1", &first)
		edits.setNext("m-1", &second)
		// assert
		assert.Equal(t, "y", *edits.byID["m-1"].next)
	})
}

func TestSameTarget(t *testing.T) {
	t.Parallel()

	t.Run("treat a NULL successor and an empty request as equal", func(t *testing.T) {
		assert.True(t, sameTarget(nil, ""))
	})

	t.Run("report a NULL successor as different from a named one", func(t *testing.T) {
		assert.False(t, sameTarget(nil, "m-2"))
	})

	t.Run("compare a stored successor against the request", func(t *testing.T) {
		stored := "m-2"
		assert.True(t, sameTarget(&stored, "m-2"))
		assert.False(t, sameTarget(&stored, "m-3"))
	})
}
