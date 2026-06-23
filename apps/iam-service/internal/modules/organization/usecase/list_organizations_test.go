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

func TestQuery_ListOrganizations(t *testing.T) {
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

	t.Run("return error when ListOrganizations fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrganizationsInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrganizations(ctx, gomock.Any(), orgdb.ListOrganizationsParams{Limit: 10, Offset: 0}).Return(nil, errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrganizations(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return error when CountOrganizations fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrganizationsInput{Offset: 0, Limit: 10}
		s.mockDB.EXPECT().ListOrganizations(ctx, gomock.Any(), orgdb.ListOrganizationsParams{Limit: 10, Offset: 0}).Return([]orgdb.Organization{{ID: "org-1"}}, nil)
		s.mockDB.EXPECT().CountOrganizations(ctx, gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		rows, total, err := s.sut.ListOrganizations(ctx, in)
		// assert
		assert.Nil(t, rows)
		assert.Zero(t, total)
		assert.Error(t, err)
	})

	t.Run("return list when fetched successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.ListOrganizationsInput{Offset: 0, Limit: 10}
		dbRows := []orgdb.Organization{{ID: "org-1"}, {ID: "org-2"}}
		s.mockDB.EXPECT().ListOrganizations(ctx, gomock.Any(), orgdb.ListOrganizationsParams{Limit: 10, Offset: 0}).Return(dbRows, nil)
		s.mockDB.EXPECT().CountOrganizations(ctx, gomock.Any()).Return(int64(2), nil)
		// act
		rows, total, err := s.sut.ListOrganizations(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.Len(t, rows, 2)
		assert.Equal(t, int64(2), total)
	})
}
