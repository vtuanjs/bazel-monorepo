package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	"go.uber.org/mock/gomock"
)

func TestQuery_ListOrgMembers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *query
		mockDB *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &query{querier: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when ListOrgMembers fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrgMembers fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return([]orgdb.ListOrgMembersRow{{ID: "member-1"}}, nil)
		s.mockDB.EXPECT().CountOrgMembers(ctx, gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).Return(int64(0), errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when listing role ids fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		dbRows := []orgdb.ListOrgMembersRow{{ID: "member-1", OrgID: "org-1"}}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrgMembers(ctx, gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).Return(int64(1), nil)
		s.mockDB.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "member-1"}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return list with role ids when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgMembersInput{OrgID: "org-1", Offset: 0, Limit: 10}
		dbRows := []orgdb.ListOrgMembersRow{{ID: "member-1", OrgID: "org-1", UserEmail: "a@b.com", UserName: "A B"}}
		s.mockDB.EXPECT().ListOrgMembers(ctx, gomock.Any(), orgdb.ListOrgMembersParams{OrgID: "org-1", Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrgMembers(ctx, gomock.Any(), orgdb.CountOrgMembersParams{OrgID: "org-1"}).Return(int64(1), nil)
		s.mockDB.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "member-1"}).Return([]string{"role-1"}, nil)
		// act
		rows, total, err := s.sut.ListOrgMembers(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Len(t, rows, 1)
		assert.Equal(t, int64(1), total)
		assert.Equal(t, []string{"role-1"}, rows[0].RoleIDs)
		assert.Equal(t, "a@b.com", rows[0].Email)
		assert.Equal(t, "A B", rows[0].Name)
	})
}
