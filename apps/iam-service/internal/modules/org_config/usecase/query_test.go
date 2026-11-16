package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	mock_org_config_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func ptr(s string) *string { return &s }

func TestQuery_ListOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_config_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_config_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{q: mockDB},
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

func TestQuery_GetOrgConfig(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_config_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_config_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{q: mockDB},
			mockDB: mockDB,
		}
	}

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "key-name"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgConfig(ctx, "org-1", "key-name")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "missing-key"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgConfig(ctx, "org-1", "missing-key")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org config when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &ocdb.GetOrgConfigByKeyNameRow{
			ID:      "cfg-1",
			OrgID:   "org-1",
			KeyID:   "key-uuid-1",
			KeyName: "feature-x",
			Value:   "true",
		}
		s.mockDB.EXPECT().GetOrgConfigByKeyName(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyNameParams{OrgID: "org-1", Name: "feature-x"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgConfig(ctx, "org-1", "feature-x")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "cfg-1", out.ID)
		assert.Equal(t, "key-uuid-1", out.KeyID)
		assert.Equal(t, "feature-x", out.KeyName)
		assert.Equal(t, "true", out.Value)
	})
}

func TestQuery_ListAllOrgConfigs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut    *Query
		mockDB *mock_org_config_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mockDB := mock_org_config_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:    &Query{q: mockDB},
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
			Return([]ocdb.ListAllOrgConfigsRow{}, nil)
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
			Return([]ocdb.ListAllOrgConfigsRow{}, nil)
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
		in := domain.ListAllOrgConfigsInput{Limit: 10, Offset: 5}
		rows := []ocdb.ListAllOrgConfigsRow{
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
