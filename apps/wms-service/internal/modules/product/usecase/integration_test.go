//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/domain"
	productrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type ProductSuite struct {
	testutil.DBSuite
	cmd *command
	qry *query
}

func TestProductSuite(t *testing.T) {
	suite.Run(t, new(ProductSuite))
}

func (s *ProductSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *ProductSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE products CASCADE`)
	s.Require().NoError(err)
	cRepo := counterrepo.NewPostgres(s.Pool)
	cCmd := counterusecase.NewCommand(s.Pool, cRepo)
	repo := productrepo.NewPostgres(s.Pool)
	pgRepo := productrepo.NewProductGroupPostgres(s.Pool)
	s.cmd = NewCommand(repo, pgRepo, cCmd)
	s.qry = NewQuery(s.Pool)
}

func strPtr(v string) *string   { return &v }
func f64Ptr(v float64) *float64 { return &v }

func (s *ProductSuite) TestSaveProduct_Insert() {
	input := SaveProductInput{
		ID:          "prod-integ-1",
		OrgID:       "org-1",
		Name:        "Widget",
		Code:        strPtr("WGT-001"),
		SKU:         strPtr("SKU-001"),
		Barcode:     strPtr("1234567890"),
		ProductType: domain.ProductTypeProduct,
		StorageType: domain.StorageTypeNormal,
		UOM:         strPtr("PCS"),
		Weight:      f64Ptr(1.5),
	}

	out, err := s.cmd.SaveProduct(s.Ctx, input)

	s.Require().NoError(err)
	s.Equal("prod-integ-1", out.ID)
	s.Equal("Widget", out.Name)
	s.Equal(domain.ProductTypeProduct, out.ProductType)

	// Verify persisted
	var name string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name FROM products WHERE id = $1`, out.ID,
	).Scan(&name))
	s.Equal("Widget", name)
}

func (s *ProductSuite) TestGetProductByID_Found() {
	input := SaveProductInput{
		ID:          "prod-integ-2",
		OrgID:       "org-1",
		Name:        "Gadget",
		ProductType: domain.ProductTypeProduct,
		StorageType: domain.StorageTypeNormal,
	}
	_, err := s.cmd.SaveProduct(s.Ctx, input)
	s.Require().NoError(err)

	out, err := s.cmd.products.GetProductByID(s.Ctx, "prod-integ-2", "org-1")

	s.Require().NoError(err)
	s.Equal("prod-integ-2", out.ID)
	s.Equal("Gadget", out.Name)
}

func (s *ProductSuite) TestListProducts_WithSearchFilter() {
	products := []SaveProductInput{
		{ID: "p-1", OrgID: "org-1", Name: "Alpha Widget", Code: strPtr("AWG"), ProductType: domain.ProductTypeProduct, StorageType: domain.StorageTypeNormal},
		{ID: "p-2", OrgID: "org-1", Name: "Beta Gadget", Code: strPtr("BGA"), ProductType: domain.ProductTypeMaterial, StorageType: domain.StorageTypeNormal},
		{ID: "p-3", OrgID: "org-1", Name: "Gamma Tool", Code: strPtr("GTO"), ProductType: domain.ProductTypeProduct, StorageType: domain.StorageTypeCold},
	}
	for _, p := range products {
		_, err := s.cmd.SaveProduct(s.Ctx, p)
		s.Require().NoError(err)
	}

	search := "Widget"
	q := productdb.New()
	rows, err := q.ListProducts(s.Ctx, s.Tx, productdb.ListProductsParams{
		OrgID:  "org-1",
		Search: &search,
		Lmt:    20,
		Off:    0,
	})
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Equal("Alpha Widget", rows[0].Name)

	count, err := q.CountProducts(s.Ctx, s.Tx, productdb.CountProductsParams{
		OrgID:  "org-1",
		Search: &search,
	})
	s.Require().NoError(err)
	s.Equal(int64(1), count)
}

func (s *ProductSuite) TestSaveProduct_Upsert() {
	input := SaveProductInput{
		ID:          "prod-upsert-1",
		OrgID:       "org-1",
		Name:        "Original",
		ProductType: domain.ProductTypeProduct,
		StorageType: domain.StorageTypeNormal,
	}
	_, err := s.cmd.SaveProduct(s.Ctx, input)
	s.Require().NoError(err)

	input.Name = "Updated"
	out, err := s.cmd.SaveProduct(s.Ctx, input)
	s.Require().NoError(err)
	s.Equal("Updated", out.Name)
	s.Equal(int32(2), out.Version)
}
