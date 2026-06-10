package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	mock_org_config_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/mock"
	"go.uber.org/mock/gomock"
)

func TestQuery_ListAllOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *query
		mockDB *mock_org_config_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_config_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &query{q: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when list query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListAllOrgConfigsInput{Limit: 10}
		s.mockDB.EXPECT().ListAllOrgConfigs(ctx, gomock.Any(), ocdb.ListAllOrgConfigsParams{Limit: 10, Offset: 0}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.ListAllOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when count query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListAllOrgConfigsInput{Limit: 10}
		s.mockDB.EXPECT().ListAllOrgConfigs(ctx, gomock.Any(), ocdb.ListAllOrgConfigsParams{Limit: 10, Offset: 0}).
			Return([]*ocdb.ListAllOrgConfigsRow{}, nil)
		s.mockDB.EXPECT().CountAllOrgConfigs(ctx, gomock.Any()).
			Return(int64(0), errors.New("db error"))
		// act
		out, err := s.sut.ListAllOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("use default limit of 50 when limit is zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListAllOrgConfigsInput{Limit: 0}
		s.mockDB.EXPECT().ListAllOrgConfigs(ctx, gomock.Any(), ocdb.ListAllOrgConfigsParams{Limit: 50, Offset: 0}).
			Return([]*ocdb.ListAllOrgConfigsRow{}, nil)
		s.mockDB.EXPECT().CountAllOrgConfigs(ctx, gomock.Any()).
			Return(int64(0), nil)
		// act
		out, err := s.sut.ListAllOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 0, out.Total)
		assert.Empty(t, out.Items)
	})

	t.Run("return all entries and total when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListAllOrgConfigsInput{Limit: 10, Skip: 5}
		rows := []*ocdb.ListAllOrgConfigsRow{
			{OrgID: "org-1", KeyName: "THEME", Value: "dark"},
			{OrgID: "org-2", KeyName: "LANG", Value: "en"},
		}
		s.mockDB.EXPECT().ListAllOrgConfigs(ctx, gomock.Any(), ocdb.ListAllOrgConfigsParams{Limit: 10, Offset: 5}).
			Return(rows, nil)
		s.mockDB.EXPECT().CountAllOrgConfigs(ctx, gomock.Any()).
			Return(int64(20), nil)
		// act
		out, err := s.sut.ListAllOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 20, out.Total)
		assert.Len(t, out.Items, 2)
		assert.Equal(t, "org-1", out.Items[0].OrgID)
		assert.Equal(t, "THEME", out.Items[0].KeyName)
		assert.Equal(t, "dark", out.Items[0].Value)
	})
}
