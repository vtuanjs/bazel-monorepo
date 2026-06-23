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

func ptr(s string) *string { return &s }

func TestQuery_ListOrgConfigs(t *testing.T) {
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
		in := domain.ListOrgConfigsInput{OrgID: ptr("org-1"), Limit: 10}
		s.mockDB.EXPECT().ListOrgConfigs(ctx, gomock.Any(), ocdb.ListOrgConfigsParams{OrgID: ptr("org-1"), Lmt: 10, Off: 0}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.ListOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return error when count query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgConfigsInput{OrgID: ptr("org-1"), Limit: 10}
		s.mockDB.EXPECT().ListOrgConfigs(ctx, gomock.Any(), ocdb.ListOrgConfigsParams{OrgID: ptr("org-1"), Lmt: 10, Off: 0}).
			Return([]ocdb.ListOrgConfigsRow{}, nil)
		s.mockDB.EXPECT().CountOrgConfigs(ctx, gomock.Any(), ocdb.CountOrgConfigsParams{OrgID: ptr("org-1")}).
			Return(int64(0), errors.New("db error"))
		// act
		out, err := s.sut.ListOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("use default limit of 50 when limit is zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgConfigsInput{OrgID: ptr("org-1"), Limit: 0}
		s.mockDB.EXPECT().ListOrgConfigs(ctx, gomock.Any(), ocdb.ListOrgConfigsParams{OrgID: ptr("org-1"), Lmt: 50, Off: 0}).
			Return([]ocdb.ListOrgConfigsRow{}, nil)
		s.mockDB.EXPECT().CountOrgConfigs(ctx, gomock.Any(), ocdb.CountOrgConfigsParams{OrgID: ptr("org-1")}).
			Return(int64(0), nil)
		// act
		out, err := s.sut.ListOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 0, out.Total)
		assert.Empty(t, out.Items)
	})

	t.Run("return list and total when successful", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrgConfigsInput{OrgID: ptr("org-1"), Limit: 10, Offset: 5}
		rows := []ocdb.ListOrgConfigsRow{
			{ID: "cfg-1", OrgID: "org-1", KeyID: "key-1", KeyName: "feature-x", Value: "true"},
			{ID: "cfg-2", OrgID: "org-1", KeyID: "key-2", KeyName: "feature-y", Value: "false"},
		}
		s.mockDB.EXPECT().ListOrgConfigs(ctx, gomock.Any(), ocdb.ListOrgConfigsParams{OrgID: ptr("org-1"), Lmt: 10, Off: 5}).
			Return(rows, nil)
		s.mockDB.EXPECT().CountOrgConfigs(ctx, gomock.Any(), ocdb.CountOrgConfigsParams{OrgID: ptr("org-1")}).
			Return(int64(20), nil)
		// act
		out, err := s.sut.ListOrgConfigs(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Equal(t, 20, out.Total)
		assert.Len(t, out.Items, 2)
		assert.Equal(t, "cfg-1", out.Items[0].ID)
		assert.Equal(t, "feature-x", out.Items[0].KeyName)
	})
}
