package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"go.uber.org/mock/gomock"
)

func TestCommand_UpdateOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", []string{}, "")

	type testSuite struct {
		sut      *command
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      &command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when organization not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrganizationInput{ID: "org-1", Name: "Updated"}
		s.mockRepo.EXPECT().RetryUpdateOrganization(ctx, "org-1", gomock.Any()).Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.UpdateOrganization(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrganizationInput{ID: "org-1", Name: "Updated"}
		s.mockRepo.EXPECT().RetryUpdateOrganization(ctx, "org-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.Organization) error) (*domain.Organization, error) {
				org := &domain.Organization{ID: "org-1"}
				assert.NoError(t, mutateFn(org))
				assert.Equal(t, "Updated", org.Name)
				assert.Equal(t, "actor-1", *org.UpdatedByID)
				return nil, errors.New("db error")
			})
		// act
		out, err := s.sut.UpdateOrganization(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return organization when updated successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.UpdateOrganizationInput{ID: "org-1", Name: "Updated"}
		expected := &domain.Organization{ID: "org-1", Name: "Updated"}
		s.mockRepo.EXPECT().RetryUpdateOrganization(ctx, "org-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.Organization) error) (*domain.Organization, error) {
				org := &domain.Organization{ID: "org-1"}
				assert.NoError(t, mutateFn(org))
				return expected, nil
			})
		// act
		out, err := s.sut.UpdateOrganization(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
