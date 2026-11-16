package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
	mock_location_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/mock"
)

func TestQuery_ListProvinces(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().ListProvinces(gomock.Any(), gomock.Any()).Return(nil, errors.New("db down"))
		// act
		out, err := sut.ListProvinces(ctx)
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("return an empty slice when no provinces exist", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().ListProvinces(gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		out, err := sut.ListProvinces(ctx)
		// assert
		assert.NoError(t, err)
		assert.Empty(t, out)
	})

	t.Run("map nullable columns to zero values", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange — every optional column is NULL
		mockQ.EXPECT().ListProvinces(gomock.Any(), gomock.Any()).
			Return([]locationdb.Province{{ID: "01", Name: "Hà Nội"}}, nil)
		// act
		out, err := sut.ListProvinces(ctx)
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "Hà Nội", out[0].Name)
		assert.Empty(t, out[0].Slug)
		assert.Zero(t, out[0].Lat)
		assert.Nil(t, out[0].ThirdPartyLogistic)
	})

	t.Run("pass through populated columns", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		slug, lat := "ha-noi", 21.03
		tpl := []byte(`{"ghn":{"code":"201"}}`)
		mockQ.EXPECT().ListProvinces(gomock.Any(), gomock.Any()).
			Return([]locationdb.Province{{
				ID: "01", Name: "Hà Nội", Slug: &slug, Lat: &lat, ThirdPartyLogistic: &tpl,
			}}, nil)
		// act
		out, err := sut.ListProvinces(ctx)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "ha-noi", out[0].Slug)
		assert.InDelta(t, 21.03, out[0].Lat, 0.001)
		assert.JSONEq(t, `{"ghn":{"code":"201"}}`, string(out[0].ThirdPartyLogistic))
	})
}

func TestQuery_ListDistricts(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().ListDistrictsByProvince(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := sut.ListDistricts(ctx, "01")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("scope the query to the requested province", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().ListDistrictsByProvince(gomock.Any(), gomock.Any(),
			locationdb.ListDistrictsByProvinceParams{ProvinceID: "01"}).
			Return([]locationdb.District{{ID: "001", ParentCode: "01", Name: "Ba Đình"}}, nil)
		// act
		out, err := sut.ListDistricts(ctx, "01")
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "01", out[0].ParentCode)
	})
}

func TestQuery_ListWards(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	t.Run("return error when the query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange
		mockQ.EXPECT().ListWardsByDistrict(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("db down"))
		// act
		out, err := sut.ListWards(ctx, "001")
		// assert
		assert.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("scope the query to the requested district", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockQ := mock_location_repo.NewMockQuerier(ctrl)
		sut := &Query{q: mockQ}
		// arrange — ward name is nullable in the legacy data
		mockQ.EXPECT().ListWardsByDistrict(gomock.Any(), gomock.Any(),
			locationdb.ListWardsByDistrictParams{DistrictID: "001"}).
			Return([]locationdb.Ward{{ID: "00001", ParentCode: "001"}}, nil)
		// act
		out, err := sut.ListWards(ctx, "001")
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "001", out[0].ParentCode)
		assert.Empty(t, out[0].Name)
	})
}
