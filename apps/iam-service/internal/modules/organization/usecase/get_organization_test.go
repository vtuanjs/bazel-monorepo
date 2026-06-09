package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestQuery_GetOrganization(t *testing.T) {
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

	t.Run("return error when db fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(nil, nil)
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, out)
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return organization when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &orgdb.Organization{ID: "org-1", Name: "Test", Code: "TST"}
		s.mockDB.EXPECT().GetOrganizationByID(ctx, gomock.Any(), orgdb.GetOrganizationByIDParams{ID: "org-1"}).Return(row, nil)
		// act
		out, err := s.sut.GetOrganization(ctx, "org-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "org-1", out.ID)
		assert.Equal(t, "Test", out.Name)
	})
}
