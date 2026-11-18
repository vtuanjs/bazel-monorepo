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

func TestCommand_CreateCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *Command
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
		mockQ       *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &Command{mappingRepo: mapping, q: q}, mockMapping: mapping, mockQ: q}
	}

	input := domain.CreateCustomFieldMappingInput{
		OrgID:         "org-1",
		Entity:        domain.EntityReceiptNote,
		CustomFieldID: "cf-1",
		DisplayRules:  domain.DisplayRules{DisplayName: "Ho ten", DisplayOnWeb: true},
	}

	textField := &customfielddb.CustomField{ID: "cf-1", OrgID: "org-1", Name: "HoTen", Type: customfielddb.CustomFieldTypeTEXT}

	t.Run("return not found when the custom field does not exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when the custom field lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errBoom)
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("reject an unknown entity", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(textField, nil)
		bad := input
		bad.Entity = "NotAnEntity"
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, bad)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject a signature mapping over a non-signature field", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(textField, nil)
		signature := input
		signature.Type = domain.MappingTypeSignature
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, signature)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("make the first mapping of an entity the list head", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(textField, nil)
		s.mockQ.EXPECT().FindCustomFieldMappingTail(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		s.mockMapping.EXPECT().InsertCustomFieldMapping(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, m *domain.CustomFieldMapping) (*domain.CustomFieldMapping, error) {
				return m, nil
			})
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.True(t, out.IsHead)
		assert.Empty(t, out.Next)
	})

	t.Run("append to the tail when the entity already has mappings", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(textField, nil)
		s.mockQ.EXPECT().FindCustomFieldMappingTail(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&customfielddb.CustomFieldMapping{ID: "m-tail", OrgID: "org-1"}, nil)
		var newID string
		s.mockMapping.EXPECT().InsertCustomFieldMapping(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, m *domain.CustomFieldMapping) (*domain.CustomFieldMapping, error) {
				newID = m.ID
				return m, nil
			})
		var tail domain.CustomFieldMapping
		s.mockMapping.EXPECT().RetryUpdateCustomFieldMapping(gomock.Any(), "m-tail", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.CustomFieldMapping) error) (*domain.CustomFieldMapping, error) {
				tail = domain.CustomFieldMapping{ID: "m-tail", OrgID: "org-1"}
				err := mutateFn(&tail)
				return &tail, err
			})
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.False(t, out.IsHead)
		assert.Equal(t, newID, *tail.Next)
	})

	t.Run("return duplicate when the field is already mapped to the entity", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(textField, nil)
		s.mockQ.EXPECT().FindCustomFieldMappingTail(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		s.mockMapping.EXPECT().InsertCustomFieldMapping(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("CUSTOM_FIELD_MAPPING_ALREADY_EXISTS", "dup", nil))
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("blank the display flags a signature mapping may not carry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		signatureField := &customfielddb.CustomField{ID: "cf-2", OrgID: "org-1", Name: "Ky", Type: customfielddb.CustomFieldTypeSIGNATURE}
		s.mockQ.EXPECT().GetCustomFieldByID(gomock.Any(), gomock.Any(), gomock.Any()).Return(signatureField, nil)
		s.mockQ.EXPECT().FindCustomFieldMappingTail(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		s.mockMapping.EXPECT().InsertCustomFieldMapping(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, m *domain.CustomFieldMapping) (*domain.CustomFieldMapping, error) {
				return m, nil
			})
		// act
		out, err := s.sut.CreateCustomFieldMapping(ctx, domain.CreateCustomFieldMappingInput{
			OrgID:         "org-1",
			Entity:        domain.EntityReceiptNote,
			Type:          domain.MappingTypeSignature,
			CustomFieldID: "cf-2",
			DisplayRules:  domain.DisplayRules{DisplayName: "Chu ky", DisplayOnWeb: true, DisplayOnMobile: true, IsDisplayOnDocument: true},
		})
		// assert
		assert.NoError(t, err)
		assert.False(t, out.DisplayOnWeb)
		assert.False(t, out.DisplayOnMobile)
		assert.True(t, out.IsDisplayOnDocument)
	})
}

func TestDomain_NormalizeDisplayRules(t *testing.T) {
	t.Parallel()

	t.Run("reject an empty display name", func(t *testing.T) {
		_, err := domain.NormalizeDisplayRules(domain.MappingTypeField, domain.DisplayRules{})
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject mobile editing on a field hidden from mobile", func(t *testing.T) {
		_, err := domain.NormalizeDisplayRules(domain.MappingTypeField, domain.DisplayRules{
			DisplayName: "x", IsAllowMobileModified: true,
		})
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject a required field hidden from the web", func(t *testing.T) {
		_, err := domain.NormalizeDisplayRules(domain.MappingTypeField, domain.DisplayRules{
			DisplayName: "x", Required: true,
		})
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("keep valid rules untouched for a plain field", func(t *testing.T) {
		got, err := domain.NormalizeDisplayRules(domain.MappingTypeField, domain.DisplayRules{
			DisplayName: "x", DisplayOnWeb: true, DisplayOnMobile: true, IsAllowMobileModified: true, Required: true,
		})
		assert.NoError(t, err)
		assert.True(t, got.Required)
		assert.True(t, got.IsAllowMobileModified)
	})
}

func TestCommand_UpdateCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *Command
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		return &testSuite{sut: &Command{mappingRepo: mapping}, mockMapping: mapping}
	}

	runMutation := func(s *testSuite, loaded *domain.CustomFieldMapping) {
		s.mockMapping.EXPECT().RetryUpdateCustomFieldMapping(gomock.Any(), "m-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.CustomFieldMapping) error) (*domain.CustomFieldMapping, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
	}

	t.Run("reject a required field hidden from the web", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.CustomFieldMapping{ID: "m-1", OrgID: "org-1", Type: domain.MappingTypeField})
		// act
		out, err := s.sut.UpdateCustomFieldMapping(ctx, domain.UpdateCustomFieldMappingInput{
			ID: "m-1", OrgID: "org-1",
			DisplayRules: domain.DisplayRules{DisplayName: "Ho ten", Required: true},
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockMapping.EXPECT().RetryUpdateCustomFieldMapping(gomock.Any(), "m-1", "org-1", gomock.Any()).
			Return(nil, errs.NewConflictError("CUSTOM_FIELD_MAPPING_UPDATE_CONFLICT", "conflict", nil))
		// act
		out, err := s.sut.UpdateCustomFieldMapping(ctx, domain.UpdateCustomFieldMappingInput{
			ID: "m-1", OrgID: "org-1",
			DisplayRules: domain.DisplayRules{DisplayName: "Ho ten", DisplayOnWeb: true},
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("rewrite the display rules and stamp the actor", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.CustomFieldMapping{ID: "m-1", OrgID: "org-1", Type: domain.MappingTypeField, DisplayName: "old"}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateCustomFieldMapping(ctx, domain.UpdateCustomFieldMappingInput{
			ID: "m-1", OrgID: "org-1",
			DisplayRules: domain.DisplayRules{
				DisplayName: "Ho va ten", DisplayOnWeb: true, DisplayOnMobile: true,
				IsAllowMobileModified: true, Required: true, IsDisplayOnDocument: true,
			},
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "Ho va ten", out.DisplayName)
		assert.True(t, out.Required)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})

	t.Run("leave the list position untouched", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		next := "m-2"
		loaded := &domain.CustomFieldMapping{ID: "m-1", OrgID: "org-1", Type: domain.MappingTypeField, IsHead: true, Next: &next}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateCustomFieldMapping(ctx, domain.UpdateCustomFieldMappingInput{
			ID: "m-1", OrgID: "org-1",
			DisplayRules: domain.DisplayRules{DisplayName: "Ho ten", DisplayOnWeb: true},
		})
		// assert
		assert.NoError(t, err)
		assert.True(t, out.IsHead)
		assert.Equal(t, "m-2", out.Next)
	})

	t.Run("keep a signature mapping off the web and mobile", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.CustomFieldMapping{ID: "m-1", OrgID: "org-1", Type: domain.MappingTypeSignature}
		runMutation(s, loaded)
		// act
		out, err := s.sut.UpdateCustomFieldMapping(ctx, domain.UpdateCustomFieldMappingInput{
			ID: "m-1", OrgID: "org-1",
			DisplayRules: domain.DisplayRules{DisplayName: "Chu ky", DisplayOnWeb: true, DisplayOnMobile: true},
		})
		// assert
		assert.NoError(t, err)
		assert.False(t, out.DisplayOnWeb)
		assert.False(t, out.DisplayOnMobile)
	})
}

func TestCommand_DeleteCustomFieldMapping(t *testing.T) {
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
		assert.WithinDuration(t, time.Now(), deleted.UpdatedAt, time.Second)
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
