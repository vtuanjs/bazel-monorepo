package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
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
		sut         *command
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
		mockQ       *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: &command{mappingRepo: mapping, q: q}, mockMapping: mapping, mockQ: q}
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
