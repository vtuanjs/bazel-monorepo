package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	mock_custom_field_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain/mock"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	mock_custom_field_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

// fakeList is an in-memory stand-in for one entity's linked list. It backs the
// repository and querier mocks so a reorder can be asserted on the resulting
// order rather than on a sequence of individual writes.
type fakeList struct {
	nodes map[string]*domain.CustomFieldMapping
}

// newFakeList builds a list whose display order is exactly ids: the first is
// the head and each node points at its successor.
func newFakeList(ids ...string) *fakeList {
	l := &fakeList{nodes: map[string]*domain.CustomFieldMapping{}}
	for i, id := range ids {
		node := &domain.CustomFieldMapping{
			ID:     id,
			OrgID:  "org-1",
			Entity: domain.EntityReceiptNote,
			Type:   domain.MappingTypeField,
			IsHead: i == 0,
		}
		if i+1 < len(ids) {
			next := ids[i+1]
			node.Next = &next
		}
		l.nodes[id] = node
	}
	return l
}

// order walks the list from its head and returns the ids in display order.
func (l *fakeList) order() []string {
	var head *domain.CustomFieldMapping
	for _, n := range l.nodes {
		if n.IsHead {
			head = n
			break
		}
	}
	var ids []string
	seen := map[string]bool{}
	for node := head; node != nil && !seen[node.ID]; {
		seen[node.ID] = true
		ids = append(ids, node.ID)
		if node.Next == nil {
			break
		}
		node = l.nodes[*node.Next]
	}
	return ids
}

func (l *fakeList) row(n *domain.CustomFieldMapping) *customfielddb.CustomFieldMapping {
	return &customfielddb.CustomFieldMapping{
		ID:     n.ID,
		OrgID:  n.OrgID,
		Entity: customfielddb.CustomFieldEntity(n.Entity),
		Type:   customfielddb.CustomFieldMappingType(n.Type),
		IsHead: n.IsHead,
		Next:   n.Next,
	}
}

// wire attaches the fake list to the mocks the reorder path calls.
func (l *fakeList) wire(repo *mock_custom_field_domain.MockCustomFieldMappingRepository, q *mock_custom_field_repo.MockQuerier) {
	repo.EXPECT().GetCustomFieldMappingByID(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, id, _ string) (*domain.CustomFieldMapping, error) {
			node, ok := l.nodes[id]
			if !ok {
				return nil, errs.NewNotFoundError("CUSTOM_FIELD_MAPPING_NOT_FOUND", "not found", nil)
			}
			copied := *node
			return &copied, nil
		})

	q.EXPECT().GetCustomFieldMappingByID(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, _ any, arg customfielddb.GetCustomFieldMappingByIDParams) (*customfielddb.CustomFieldMapping, error) {
			node, ok := l.nodes[arg.ID]
			if !ok {
				return nil, nil
			}
			return l.row(node), nil
		})

	q.EXPECT().FindCustomFieldMappingByNext(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, _ any, arg customfielddb.FindCustomFieldMappingByNextParams) (*customfielddb.CustomFieldMapping, error) {
			for _, n := range l.nodes {
				if n.Next != nil && *n.Next == *arg.Next {
					return l.row(n), nil
				}
			}
			return nil, nil
		})

	q.EXPECT().FindCustomFieldMappingTail(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, _ any, arg customfielddb.FindCustomFieldMappingTailParams) (*customfielddb.CustomFieldMapping, error) {
			for _, n := range l.nodes {
				if n.Next == nil && n.ID != arg.ExcludeID {
					return l.row(n), nil
				}
			}
			return nil, nil
		})

	repo.EXPECT().RetryUpdateCustomFieldMapping(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes().DoAndReturn(
		func(_ context.Context, id, _ string, mutateFn func(*domain.CustomFieldMapping) error) (*domain.CustomFieldMapping, error) {
			node, ok := l.nodes[id]
			if !ok {
				return nil, errs.NewNotFoundError("CUSTOM_FIELD_MAPPING_NOT_FOUND", "not found", nil)
			}
			if err := mutateFn(node); err != nil {
				return nil, err
			}
			copied := *node
			return &copied, nil
		})
}

func TestCommand_ResortCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut  *Command
		list *fakeList
	}
	newSuite := func(ctrl *gomock.Controller, ids ...string) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		list := newFakeList(ids...)
		list.wire(repo, q)
		return &testSuite{sut: &Command{mappingRepo: repo, q: q}, list: list}
	}

	// Every case below starts from A → B → C → D and names the move by the
	// legacy branch it replaces.
	cases := []struct {
		name  string
		id    string
		next  string
		want  []string
		moved string
	}{
		{name: "move the head to the tail", id: "A", next: "", want: []string{"B", "C", "D", "A"}},
		{name: "move the head into the middle", id: "A", next: "D", want: []string{"B", "C", "A", "D"}},
		{name: "move the tail to the head", id: "D", next: "A", want: []string{"D", "A", "B", "C"}},
		{name: "move the tail into the middle", id: "D", next: "C", want: []string{"A", "B", "D", "C"}},
		{name: "move a middle node up", id: "C", next: "B", want: []string{"A", "C", "B", "D"}},
		{name: "move a middle node to the tail", id: "B", next: "", want: []string{"A", "C", "D", "B"}},
		{name: "move a middle node to the head", id: "C", next: "A", want: []string{"C", "A", "B", "D"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			s := newSuite(ctrl, "A", "B", "C", "D")
			// arrange
			// act
			out, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
				ID: tc.id, OrgID: "org-1", Next: tc.next,
			})
			// assert
			require.NoError(t, err)
			assert.Equal(t, tc.want, s.list.order())
			assert.Equal(t, tc.id, out.ID)
		})
	}

	t.Run("leave the list alone when the node is already in place", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C", "D")
		// arrange
		// act
		out, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "B", OrgID: "org-1", Next: "C",
		})
		// assert
		require.NoError(t, err)
		assert.Equal(t, []string{"A", "B", "C", "D"}, s.list.order())
		assert.Equal(t, "B", out.ID)
	})

	t.Run("leave the list alone when the tail is moved to the tail", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C", "D")
		// arrange
		// act
		_, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "D", OrgID: "org-1", Next: "",
		})
		// assert
		require.NoError(t, err)
		assert.Equal(t, []string{"A", "B", "C", "D"}, s.list.order())
	})

	t.Run("keep a single node the head when it is moved to the tail", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B")
		// arrange
		// act
		_, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "A", OrgID: "org-1", Next: "",
		})
		// assert
		require.NoError(t, err)
		assert.Equal(t, []string{"B", "A"}, s.list.order())
		assert.True(t, s.list.nodes["B"].IsHead)
		assert.False(t, s.list.nodes["A"].IsHead)
	})

	t.Run("return validation error when a node is moved before itself", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		out, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "B", OrgID: "org-1", Next: "B",
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return not found when the target does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		out, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "A", OrgID: "org-1", Next: "ghost",
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return not found when the node itself does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B")
		// arrange
		// act
		out, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "ghost", OrgID: "org-1", Next: "A",
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("refuse to splice a node into another entity's list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B")
		// arrange — C belongs to a different entity's list
		s.list.nodes["C"] = &domain.CustomFieldMapping{
			ID: "C", OrgID: "org-1", Entity: domain.EntityPicklist, Type: domain.MappingTypeField, IsHead: true,
		}
		// act
		out, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "A", OrgID: "org-1", Next: "C",
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("stamp the actor on every node it rewrites", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		_, err := s.sut.ResortCustomFieldMapping(ctx, domain.ResortCustomFieldMappingInput{
			ID: "A", OrgID: "org-1", Next: "",
		})
		// assert
		require.NoError(t, err)
		assert.Equal(t, "actor-1", *s.list.nodes["A"].UpdatedByID)
		assert.WithinDuration(t, time.Now(), s.list.nodes["A"].UpdatedAt, time.Second)
		assert.Equal(t, "actor-1", *s.list.nodes["B"].UpdatedByID)
		assert.WithinDuration(t, time.Now(), s.list.nodes["B"].UpdatedAt, time.Second)
	})
}
