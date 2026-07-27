package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	mock_custom_field_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain/mock"
	mock_custom_field_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_DeleteCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut  *command
		list *fakeList
	}
	newSuite := func(ctrl *gomock.Controller, ids ...string) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		list := newFakeList(ids...)
		list.wire(repo, q)
		return &testSuite{sut: &command{mappingRepo: repo, q: q}, list: list}
	}

	// remaining drops the soft-deleted nodes so order() reflects the live list.
	remaining := func(s *testSuite) []string {
		for id, n := range s.list.nodes {
			if n.DeletedAt != nil {
				delete(s.list.nodes, id)
			}
		}
		return s.list.order()
	}

	t.Run("promote the successor when the head is deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		err := s.sut.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{ID: "A", OrgID: "org-1"})
		// assert
		require.NoError(t, err)
		assert.Equal(t, []string{"B", "C"}, remaining(s))
	})

	t.Run("close the gap when a middle node is deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		err := s.sut.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{ID: "B", OrgID: "org-1"})
		// assert
		require.NoError(t, err)
		assert.Equal(t, []string{"A", "C"}, remaining(s))
	})

	t.Run("clear the predecessor's pointer when the tail is deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		err := s.sut.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{ID: "C", OrgID: "org-1"})
		// assert
		require.NoError(t, err)
		assert.Equal(t, []string{"A", "B"}, remaining(s))
		assert.Nil(t, s.list.nodes["B"].Next)
	})

	t.Run("empty the list when its only node is deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A")
		// arrange
		// act
		err := s.sut.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{ID: "A", OrgID: "org-1"})
		// assert
		require.NoError(t, err)
		assert.Empty(t, remaining(s))
	})

	t.Run("detach the deleted node from the list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A", "B", "C")
		// arrange
		// act
		err := s.sut.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{ID: "A", OrgID: "org-1"})
		// assert
		require.NoError(t, err)
		deleted := s.list.nodes["A"]
		assert.NotNil(t, deleted.DeletedAt)
		assert.False(t, deleted.IsHead)
		assert.Nil(t, deleted.Next)
		assert.Equal(t, "actor-1", *deleted.UpdatedByID)
	})

	t.Run("return not found when the mapping does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl, "A")
		// arrange
		// act
		err := s.sut.DeleteCustomFieldMapping(ctx, domain.DeleteCustomFieldMappingInput{ID: "ghost", OrgID: "org-1"})
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})
}
