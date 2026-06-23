package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	mock_org_config_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestQuery_GetOrgConfig(t *testing.T) {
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

	t.Run("return error when querier fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyID(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyIDParams{OrgID: "org-1", KeyID: "key-1"}).
			Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrgConfig(ctx, "org-1", "key-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrgConfigByKeyID(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyIDParams{OrgID: "org-1", KeyID: "key-missing"}).
			Return(nil, nil)
		// act
		out, err := s.sut.GetOrgConfig(ctx, "org-1", "key-missing")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return org config when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &ocdb.GetOrgConfigByKeyIDRow{
			ID:      "cfg-1",
			OrgID:   "org-1",
			KeyID:   "key-1",
			KeyName: "feature-x",
			Value:   "true",
		}
		s.mockDB.EXPECT().GetOrgConfigByKeyID(ctx, gomock.Any(), ocdb.GetOrgConfigByKeyIDParams{OrgID: "org-1", KeyID: "key-1"}).
			Return(row, nil)
		// act
		out, err := s.sut.GetOrgConfig(ctx, "org-1", "key-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "cfg-1", out.ID)
		assert.Equal(t, "key-1", out.KeyID)
		assert.Equal(t, "feature-x", out.KeyName)
		assert.Equal(t, "true", out.Value)
	})
}
