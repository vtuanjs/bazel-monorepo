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
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	mock_custom_field_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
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
		sut      *Command
		mockRepo *mock_custom_field_domain.MockCustomFieldRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldRepository(ctrl)
		return &testSuite{sut: &Command{repo: repo}, mockRepo: repo}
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
		assert.WithinDuration(t, time.Now(), captured.UpdatedAt, time.Second)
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

func TestCommand_UpdateCustomField(t *testing.T) {
	t.Parallel()
	// A stub tx in the context makes transaction.WithTx run inline — the
	// command's pool is nil in unit tests.
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *Command
		mockRepo    *mock_custom_field_domain.MockCustomFieldRepository
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldRepository(ctrl)
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		return &testSuite{
			sut:         &Command{repo: repo, mappingRepo: mapping},
			mockRepo:    repo,
			mockMapping: mapping,
		}
	}

	// runMutation makes the repo mock behave like the real RetryUpdate: it hands
	// the loaded aggregate to the closure and returns the mutated value.
	runMutation := func(s *testSuite, loaded *domain.CustomField) {
		s.mockRepo.EXPECT().RetryUpdateCustomField(gomock.Any(), "cf-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.CustomField) error) (*domain.CustomField, error) {
				if err := mutateFn(loaded); err != nil {
					return nil, err
				}
				return loaded, nil
			})
	}

	input := domain.UpdateCustomFieldInput{
		ID:        "cf-1",
		OrgID:     "org-1",
		ExtraData: bytesPtr(`{"selectConfig":{"multiple":true,"options":["HN","HCM"]}}`),
	}

	t.Run("refuse to update anything but a SELECT field", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.CustomField{ID: "cf-1", OrgID: "org-1", Type: domain.FieldTypeText})
		// act
		out, err := s.sut.UpdateCustomField(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("refuse an update that drops the option list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.CustomField{ID: "cf-1", OrgID: "org-1", Type: domain.FieldTypeSelect})
		// act
		out, err := s.sut.UpdateCustomField(ctx, domain.UpdateCustomFieldInput{ID: "cf-1", OrgID: "org-1"})
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return error when the update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockRepo.EXPECT().RetryUpdateCustomField(gomock.Any(), "cf-1", "org-1", gomock.Any()).
			Return(nil, errs.NewConflictError("CUSTOM_FIELD_UPDATE_CONFLICT", "conflict", nil))
		// act
		out, err := s.sut.UpdateCustomField(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return error when the mapping snapshot refresh fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		runMutation(s, &domain.CustomField{ID: "cf-1", OrgID: "org-1", Type: domain.FieldTypeSelect})
		s.mockMapping.EXPECT().SyncCustomFieldSnapshot(gomock.Any(), gomock.Any()).Return(errBoom)
		// act
		out, err := s.sut.UpdateCustomField(ctx, input)
		// assert
		assert.Nil(t, out)
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("rewrite the options and refresh every mapping snapshot", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		loaded := &domain.CustomField{ID: "cf-1", OrgID: "org-1", Name: "City", Type: domain.FieldTypeSelect}
		runMutation(s, loaded)
		s.mockMapping.EXPECT().SyncCustomFieldSnapshot(gomock.Any(), domain.SyncCustomFieldSnapshotInput{
			OrgID:         "org-1",
			CustomFieldID: "cf-1",
			Name:          "City",
			Type:          domain.FieldTypeSelect,
			ExtraData:     input.ExtraData,
			ActorID:       "actor-1",
		}).Return(nil)
		// act
		out, err := s.sut.UpdateCustomField(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, *input.ExtraData, out.ExtraData)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})
}

func TestCommand_DeleteCustomField(t *testing.T) {
	t.Parallel()
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *Command
		mockRepo    *mock_custom_field_domain.MockCustomFieldRepository
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
		mockQ       *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldRepository(ctrl)
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:         &Command{repo: repo, mappingRepo: mapping, q: q},
			mockRepo:    repo,
			mockMapping: mapping,
			mockQ:       q,
		}
	}

	input := domain.DeleteCustomFieldInput{ID: "cf-1", OrgID: "org-1"}

	t.Run("return error when the mapping lookup fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().ListCustomFieldMappingsByCustomField(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errBoom)
		// act
		err := s.sut.DeleteCustomField(ctx, input)
		// assert
		assert.ErrorIs(t, err, errBoom)
	})

	t.Run("soft-delete the field when nothing maps it", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockQ.EXPECT().ListCustomFieldMappingsByCustomField(gomock.Any(), gomock.Any(),
			customfielddb.ListCustomFieldMappingsByCustomFieldParams{OrgID: "org-1", CustomFieldID: "cf-1"}).
			Return(nil, nil)
		var loaded domain.CustomField
		s.mockRepo.EXPECT().RetryUpdateCustomField(gomock.Any(), "cf-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.CustomField) error) (*domain.CustomField, error) {
				loaded = domain.CustomField{ID: "cf-1", OrgID: "org-1"}
				err := mutateFn(&loaded)
				return &loaded, err
			})
		// act
		err := s.sut.DeleteCustomField(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, loaded.DeletedAt)
		assert.Equal(t, "actor-1", *loaded.UpdatedByID)
		assert.WithinDuration(t, time.Now(), loaded.UpdatedAt, time.Second)
	})

	t.Run("cascade into every mapping before deleting the field", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — one lone mapping: head with no successor, so no relink is needed
		s.mockQ.EXPECT().ListCustomFieldMappingsByCustomField(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]customfielddb.CustomFieldMapping{{ID: "m-1", OrgID: "org-1", IsHead: true}}, nil)
		s.mockMapping.EXPECT().GetCustomFieldMappingByID(gomock.Any(), "m-1", "org-1").
			Return(&domain.CustomFieldMapping{ID: "m-1", OrgID: "org-1", IsHead: true}, nil)
		var deleted domain.CustomFieldMapping
		s.mockMapping.EXPECT().RetryUpdateCustomFieldMapping(gomock.Any(), "m-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.CustomFieldMapping) error) (*domain.CustomFieldMapping, error) {
				deleted = domain.CustomFieldMapping{ID: "m-1", OrgID: "org-1", IsHead: true}
				err := mutateFn(&deleted)
				return &deleted, err
			})
		s.mockRepo.EXPECT().RetryUpdateCustomField(gomock.Any(), "cf-1", "org-1", gomock.Any()).DoAndReturn(
			func(_ context.Context, _, _ string, mutateFn func(*domain.CustomField) error) (*domain.CustomField, error) {
				f := domain.CustomField{ID: "cf-1", OrgID: "org-1"}
				err := mutateFn(&f)
				return &f, err
			})
		// act
		err := s.sut.DeleteCustomField(ctx, input)
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, deleted.DeletedAt)
		assert.False(t, deleted.IsHead)
	})

	t.Run("abort when a mapping delete fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no RetryUpdateCustomField expectation: the field must survive
		s.mockQ.EXPECT().ListCustomFieldMappingsByCustomField(gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]customfielddb.CustomFieldMapping{{ID: "m-1", OrgID: "org-1"}}, nil)
		s.mockMapping.EXPECT().GetCustomFieldMappingByID(gomock.Any(), "m-1", "org-1").
			Return(nil, errs.NewNotFoundError("CUSTOM_FIELD_MAPPING_NOT_FOUND", "gone", nil))
		// act
		err := s.sut.DeleteCustomField(ctx, input)
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})
}
