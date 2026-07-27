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

func TestCommand_DeleteCustomField(t *testing.T) {
	t.Parallel()
	ctx := testutil.StubTxCtx(context.Background())
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *command
		mockRepo    *mock_custom_field_domain.MockCustomFieldRepository
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
		mockQ       *mock_custom_field_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		repo := mock_custom_field_domain.NewMockCustomFieldRepository(ctrl)
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		q := mock_custom_field_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:         &command{repo: repo, mappingRepo: mapping, q: q},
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
