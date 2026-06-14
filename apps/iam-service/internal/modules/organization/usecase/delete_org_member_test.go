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

func TestCommand_DeleteOrgMember(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = cserver.SetAuthClaims(ctx, "user-1", "jti", []string{}, "")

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

	t.Run("return error when member not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().RetryUpdateOrgMember(ctx, "member-1", gomock.Any()).Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.DeleteOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockRepo.EXPECT().RetryUpdateOrgMember(ctx, "member-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.OrgMember) error) (*domain.OrgMember, error) {
				m := &domain.OrgMember{ID: "member-1"}
				assert.NoError(t, mutateFn(m))
				assert.NotNil(t, m.DeletedAt)
				assert.Equal(t, "user-1", *m.UpdatedByID)
				return nil, errors.New("db error")
			})
		// act
		out, err := s.sut.DeleteOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return member when deleted successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		expected := &domain.OrgMember{ID: "member-1"}
		s.mockRepo.EXPECT().RetryUpdateOrgMember(ctx, "member-1", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, mutateFn func(*domain.OrgMember) error) (*domain.OrgMember, error) {
				m := &domain.OrgMember{ID: "member-1"}
				assert.NoError(t, mutateFn(m))
				return expected, nil
			})
		// act
		out, err := s.sut.DeleteOrgMember(ctx, "org-1", "member-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, expected, out)
	})
}
