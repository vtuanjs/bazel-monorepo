package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	mock_custom_field_domain "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestCommand_UpdateCustomFieldMapping(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut         *command
		mockMapping *mock_custom_field_domain.MockCustomFieldMappingRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mapping := mock_custom_field_domain.NewMockCustomFieldMappingRepository(ctrl)
		return &testSuite{sut: &command{mappingRepo: mapping}, mockMapping: mapping}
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
