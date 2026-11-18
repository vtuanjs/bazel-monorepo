package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	mock_org_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestCommand_CreateOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when repo fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrganizationInput{Code: "ORG001", Name: "Org"}
		s.mockRepo.EXPECT().InsertOrganization(ctx, gomock.Any()).
			Do(func(_ context.Context, org *domain.Organization) {
				assert.Equal(t, "ORG001", org.Code)
				assert.Equal(t, "Org", org.Name)
				assert.Equal(t, "actor-1", *org.CreatedByID)
				assert.NotEmpty(t, org.ID)
			}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.CreateOrganization(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return organization when created successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateOrganizationInput{Code: "ORG001", Name: "Org"}
		expected := &domain.Organization{ID: "org-1", Name: "Org"}
		s.mockRepo.EXPECT().InsertOrganization(ctx, gomock.Any()).
			Do(func(_ context.Context, org *domain.Organization) {
				assert.Equal(t, "ORG001", org.Code)
				assert.Equal(t, "actor-1", *org.CreatedByID)
			}).
			Return(expected, nil)
		// act
		out, err := s.sut.CreateOrganization(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}

func TestCommand_UpdateOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "actor-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo},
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
				assert.NotNil(t, org.UpdatedAt)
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

func TestCommand_DeleteOrganization(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "user-1", "jti", "")

	type testSuite struct {
		sut      *Command
		mockRepo *mock_org_domain.MockOrgRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockRepo := mock_org_domain.NewMockOrgRepository(ctrl)
		return &testSuite{
			sut:      &Command{repo: mockRepo},
			mockRepo: mockRepo,
		}
	}

	t.Run("return error when organization not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().RetryUpdateOrganization(ctx, "org-1", gomock.Any()).Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.DeleteOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().RetryUpdateOrganization(ctx, "org-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.Organization) error) (*domain.Organization, error) {
				org := &domain.Organization{ID: "org-1"}
				assert.NoError(t, mutateFn(org))
				assert.NotNil(t, org.DeletedAt)
				assert.Equal(t, "user-1", *org.UpdatedByID)
				assert.NotNil(t, org.UpdatedAt)
				return nil, errors.New("db error")
			})
		// act
		out, err := s.sut.DeleteOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return organization when deleted successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		expected := &domain.Organization{ID: "org-1"}
		s.mockRepo.EXPECT().RetryUpdateOrganization(ctx, "org-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.Organization) error) (*domain.Organization, error) {
				org := &domain.Organization{ID: "org-1"}
				assert.NoError(t, mutateFn(org))
				return expected, nil
			})
		// act
		out, err := s.sut.DeleteOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
