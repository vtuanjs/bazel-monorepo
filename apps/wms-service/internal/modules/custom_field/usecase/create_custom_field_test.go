package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	mock_custom_field_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func bytesPtr(s string) *[]byte {
	b := []byte(s)
	return &b
}

func TestCommand_CreateCustomField(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_custom_field_domain.MockCustomFieldRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldRepository(ctrl)
		return &testSuite{sut: &command{repo: repo}, mockRepo: repo}
	}

	t.Run("return validation error when the type is unknown", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no repo expectation: the aggregate must reject first
		// act
		out, err := s.sut.CreateCustomField(ctx, domain.CreateCustomFieldInput{
			OrgID: "org-1", Name: "HoTen", Type: "NOT_A_TYPE",
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return validation error when the name is empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		// act
		out, err := s.sut.CreateCustomField(ctx, domain.CreateCustomFieldInput{
			OrgID: "org-1", Type: domain.FieldTypeText,
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return validation error when a SELECT field carries no selectConfig", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		// act
		out, err := s.sut.CreateCustomField(ctx, domain.CreateCustomFieldInput{
			OrgID: "org-1", Name: "City", Type: domain.FieldTypeSelect,
			ExtraData: bytesPtr(`{"radioConfig":{"options":["a"]}}`),
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the insert fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertCustomField(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("CUSTOM_FIELD_ALREADY_EXISTS", "dup", nil))
		// act
		out, err := s.sut.CreateCustomField(ctx, domain.CreateCustomFieldInput{
			OrgID: "org-1", Name: "HoTen", Type: domain.FieldTypeText,
		})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsDuplicateError(err))
	})

	t.Run("return the field and stamp the actor when the input is valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		var captured *domain.CustomField
		s.mockRepo.EXPECT().InsertCustomField(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, f *domain.CustomField) (*domain.CustomField, error) {
				captured = f
				return f, nil
			})
		// act
		out, err := s.sut.CreateCustomField(ctx, domain.CreateCustomFieldInput{
			OrgID: "org-1", Name: "City", Type: domain.FieldTypeSelect,
			ExtraData: bytesPtr(`{"selectConfig":{"multiple":false,"options":["HN"]}}`),
		})
		// assert
		assert.NoError(t, err)
		assert.NotEmpty(t, out.ID)
		assert.Equal(t, "City", out.Name)
		assert.Equal(t, "actor-1", *captured.CreatedByID)
		assert.Equal(t, "actor-1", *captured.UpdatedByID)
	})

	t.Run("accept a type that needs no configuration", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().InsertCustomField(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, f *domain.CustomField) (*domain.CustomField, error) { return f, nil })
		// act
		out, err := s.sut.CreateCustomField(ctx, domain.CreateCustomFieldInput{
			OrgID: "org-1", Name: "Note", Type: domain.FieldTypeNote,
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, string(domain.FieldTypeNote), out.Type)
	})
}

func TestDomain_ValidateExtraData(t *testing.T) {
	t.Parallel()

	t.Run("accept any payload for a type with no required config", func(t *testing.T) {
		assert.NoError(t, domain.ValidateExtraData(domain.FieldTypeText, nil))
	})

	t.Run("reject a missing payload for a type that needs config", func(t *testing.T) {
		err := domain.ValidateExtraData(domain.FieldTypeCheckbox, nil)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject a payload that is not a JSON object", func(t *testing.T) {
		err := domain.ValidateExtraData(domain.FieldTypeRadio, bytesPtr(`["a"]`))
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("reject an explicit null for the required key", func(t *testing.T) {
		err := domain.ValidateExtraData(domain.FieldTypeRangePicker, bytesPtr(`{"numberConfig":null}`))
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("accept a payload carrying the required key", func(t *testing.T) {
		err := domain.ValidateExtraData(domain.FieldTypeRangePicker, bytesPtr(`{"numberConfig":{"min":1}}`))
		assert.NoError(t, err)
	})
}

// errBoom stands in for any downstream failure.
var errBoom = errors.New("boom")
