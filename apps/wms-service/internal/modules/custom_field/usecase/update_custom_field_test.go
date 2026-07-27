package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	mock_custom_field_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_UpdateCustomField(t *testing.T) {
	t.Parallel()
	// A stub tx in the context makes transaction.WithTx run inline — the
	// command's pool is nil in unit tests.
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *command
		mockRepo    *mock_custom_field_domain.MockCustomFieldRepository
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldRepository(ctrl)
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		return &testSuite{
			sut:         &command{repo: repo, mappingRepo: mapping},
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
	})
}
