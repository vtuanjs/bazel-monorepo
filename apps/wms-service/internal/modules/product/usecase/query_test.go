package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	mock_product_repo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetProduct(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_product_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mock_product_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: NewQuery(nil, mq), mockQ: mq}
	}
	params := productdb.GetProductByIDParams{ID: "p1", OrgID: "org-1"}

	t.Run("return error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetProductByID(ctx, gomock.Any(), params).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GetProduct(ctx, "p1", "org-1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return not found when row is nil", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetProductByID(ctx, gomock.Any(), params).Return(nil, nil)
		// act
		_, err := s.sut.GetProduct(ctx, "p1", "org-1")
		// assert
		assert.True(t, errs.IsKey(err, "PRODUCT_NOT_FOUND"))
	})

	t.Run("return product when found", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetProductByID(ctx, gomock.Any(), params).
			Return(&productdb.Product{ID: "p1", OrgID: "org-1", Name: "Widget"}, nil)
		// act
		out, err := s.sut.GetProduct(ctx, "p1", "org-1")
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "p1", out.ID)
		assert.Equal(t, "Widget", out.Name)
	})
}

func TestQuery_ListProducts(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_product_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mock_product_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: NewQuery(nil, mq), mockQ: mq}
	}
	in := domain.ListProductsInput{OrgID: "org-1", Limit: 10, Offset: 0}

	t.Run("return error when list fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListProducts(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, _, err := s.sut.ListProducts(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when count fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListProducts(ctx, gomock.Any(), gomock.Any()).Return([]productdb.Product{}, nil)
		s.mockQ.EXPECT().CountProducts(ctx, gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db error"))
		// act
		_, _, err := s.sut.ListProducts(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return products and total when list succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListProducts(ctx, gomock.Any(), productdb.ListProductsParams{OrgID: "org-1", Lmt: 10, Off: 0}).
			Return([]productdb.Product{{ID: "p1"}, {ID: "p2"}}, nil)
		s.mockQ.EXPECT().CountProducts(ctx, gomock.Any(), productdb.CountProductsParams{OrgID: "org-1"}).Return(int64(7), nil)
		// act
		out, total, err := s.sut.ListProducts(ctx, in)
		// assert
		assert.NoError(t, err)
		assert.Len(t, out, 2)
		assert.Equal(t, "p2", out[1].ID)
		assert.Equal(t, int32(7), total)
	})
}

func TestQuery_GetProductByDetail(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mock_product_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mock_product_repo.NewMockQuerier(ctrl)
		return &testSuite{sut: NewQuery(nil, mq), mockQ: mq}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetProductBySkuOrBarcode(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GetProductByDetail(ctx, domain.GetProductByDetailInput{OrgID: "org-1", SKU: "S1"})
		// assert
		assert.Error(t, err)
	})

	t.Run("return not found when nothing matches", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetProductBySkuOrBarcode(ctx, gomock.Any(), gomock.Any()).Return(nil, nil)
		// act
		_, err := s.sut.GetProductByDetail(ctx, domain.GetProductByDetailInput{OrgID: "org-1", SKU: "S1"})
		// assert
		assert.True(t, errs.IsKey(err, "PRODUCT_NOT_FOUND"))
	})

	t.Run("return product and pass empty barcode as NULL when looking up by sku", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		sku := "S1"
		s.mockQ.EXPECT().GetProductBySkuOrBarcode(ctx, gomock.Any(), productdb.GetProductBySkuOrBarcodeParams{
			OrgID: "org-1", Sku: &sku, Barcode: nil,
		}).Return(&productdb.Product{ID: "p1", Sku: &sku}, nil)
		// act
		out, err := s.sut.GetProductByDetail(ctx, domain.GetProductByDetailInput{OrgID: "org-1", SKU: "S1"})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "p1", out.ID)
	})
}
