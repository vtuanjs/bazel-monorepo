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

func TestQuery_ListOrgRoles(t *testing.T) {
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

	t.Run("return error when ListOrgRoles fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgRolesInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgRoles(ctx, gomock.Any(), orgdb.ListOrgRolesParams{Limit: 10, Offset: 0}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgRoles(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrgRoles fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgRolesInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrgRoles(ctx, gomock.Any(), orgdb.ListOrgRolesParams{Limit: 10, Offset: 0}).Return([]orgdb.Role{{ID: "role-1"}}, nil)
		s.mockDB.EXPECT().CountOrgRoles(ctx, gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrgRoles(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return list when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgRolesInput{Offset: 0, Limit: 10}
		dbRows := []orgdb.Role{{ID: "role-1"}}
		s.mockDB.EXPECT().ListOrgRoles(ctx, gomock.Any(), orgdb.ListOrgRolesParams{Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrgRoles(ctx, gomock.Any()).Return(int64(1), nil)
		// act
		rows, total, err := s.sut.ListOrgRoles(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Len(t, rows, 1)
		assert.Equal(t, int64(1), total)
	})
}
