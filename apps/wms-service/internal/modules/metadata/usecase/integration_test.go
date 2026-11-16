//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"
	metadatarepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-metadata-test"

type MetadataSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestMetadataSuite(t *testing.T) {
	suite.Run(t, new(MetadataSuite))
}

func (s *MetadataSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *MetadataSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE metadata CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE products CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE counters CASCADE`)
	s.Require().NoError(err)

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	mRepo := metadatarepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, mRepo, counterCmd)
	s.qry = NewQuery(s.Pool, metadatadb.New())
}

func (s *MetadataSuite) TestCreate_ThenGet() {
	out, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID,
		Vi:    "THÙNG",
		En:    "CARTON",
		Type:  domain.TypeProductUOM,
	})
	s.Require().NoError(err)
	s.Equal("carton", out.En) // UOM names are lower-cased
	s.Equal("thùng", out.Vi)
	s.False(out.System)
	s.EqualValues(1001, out.No) // first counter value + the 1000 offset

	got, err := s.qry.GetMetadata(s.Ctx, out.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(out.ID, got.ID)
	s.False(got.IsUsed)
}

func (s *MetadataSuite) TestCreate_RejectsDuplicateNameWithinType() {
	_, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "thùng", En: "carton", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)

	_, err = s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "thùng khác", En: "carton", Type: domain.TypeProductUOM,
	})
	s.True(errs.IsDuplicateError(err), "expected duplicate error, got %v", err)
}

func (s *MetadataSuite) TestCreate_AllowsSameNameInAnotherType() {
	_, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)

	_, err = s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeLabel,
	})
	s.NoError(err)
}

func (s *MetadataSuite) TestUpdate_BumpsVersion() {
	created, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)

	updated, err := s.cmd.UpdateMetadata(s.Ctx, domain.UpdateMetadataInput{
		ID: created.ID, OrgID: testOrgID, Vi: "thùng", En: "carton", Version: created.Version,
	})
	s.Require().NoError(err)
	s.Equal("carton", updated.En)
	s.Equal(created.Version+1, updated.Version)
}

func (s *MetadataSuite) TestDelete_ThenGetReturnsNotFound() {
	created, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)

	s.Require().NoError(s.cmd.DeleteMetadata(s.Ctx, domain.DeleteMetadataInput{
		ID: created.ID, OrgID: testOrgID, Version: created.Version,
	}))

	_, err = s.qry.GetMetadata(s.Ctx, created.ID, testOrgID)
	s.True(errs.IsNotFoundError(err), "expected not found, got %v", err)
}

// A soft-deleted name is free to reuse, because the unique indexes are
// partial (WHERE deleted_at IS NULL).
func (s *MetadataSuite) TestDelete_FreesTheName() {
	created, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)
	s.Require().NoError(s.cmd.DeleteMetadata(s.Ctx, domain.DeleteMetadataInput{
		ID: created.ID, OrgID: testOrgID, Version: created.Version,
	}))

	_, err = s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.NoError(err)
}

func (s *MetadataSuite) TestList_FiltersByTypeAndSearch() {
	for _, e := range []struct {
		vi, en string
		t      domain.Type
	}{
		{"hộp", "box", domain.TypeProductUOM},
		{"thùng", "carton", domain.TypeProductUOM},
		{"dễ vỡ", "fragile", domain.TypeLabel},
	} {
		_, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
			OrgID: testOrgID, Vi: e.vi, En: e.en, Type: e.t,
		})
		s.Require().NoError(err)
	}

	uom := domain.TypeProductUOM
	list, total, err := s.qry.ListMetadata(s.Ctx, domain.ListMetadataInput{
		OrgID: testOrgID, Type: &uom, Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(2, total)
	s.Len(list, 2)

	list, total, err = s.qry.ListMetadata(s.Ctx, domain.ListMetadataInput{
		OrgID: testOrgID, Type: &uom, Search: "cart", Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(1, total)
	s.Require().Len(list, 1)
	s.Equal("carton", list[0].En)
}

func (s *MetadataSuite) TestList_IsScopedToTheOrg() {
	_, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)

	_, total, err := s.qry.ListMetadata(s.Ctx, domain.ListMetadataInput{
		OrgID: "some-other-org", Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(0, total)
}

func (s *MetadataSuite) TestResync_IsIdempotent() {
	created, err := s.cmd.ResyncMetadata(s.Ctx, domain.ResyncMetadataInput{OrgID: testOrgID})
	s.Require().NoError(err)
	s.EqualValues(len(systemCatalog), created)

	// A second run inserts nothing.
	again, err := s.cmd.ResyncMetadata(s.Ctx, domain.ResyncMetadataInput{OrgID: testOrgID})
	s.Require().NoError(err)
	s.EqualValues(0, again)

	all, err := s.qry.AllMetadata(s.Ctx, domain.AllMetadataInput{OrgID: testOrgID})
	s.Require().NoError(err)
	s.Len(all, len(systemCatalog))
}

func (s *MetadataSuite) TestResync_SeedsSystemRowsThatCannotBeEdited() {
	_, err := s.cmd.ResyncMetadata(s.Ctx, domain.ResyncMetadataInput{OrgID: testOrgID})
	s.Require().NoError(err)

	combo := domain.TypeComboUOM
	all, err := s.qry.AllMetadata(s.Ctx, domain.AllMetadataInput{OrgID: testOrgID, Type: &combo})
	s.Require().NoError(err)
	s.Require().Len(all, 1)
	s.True(all[0].System)

	_, err = s.cmd.UpdateMetadata(s.Ctx, domain.UpdateMetadataInput{
		ID: all[0].ID, OrgID: testOrgID, Vi: "x", En: "y", Version: all[0].Version,
	})
	s.True(errs.IsForbiddenError(err), "expected forbidden, got %v", err)

	err = s.cmd.DeleteMetadata(s.Ctx, domain.DeleteMetadataInput{
		ID: all[0].ID, OrgID: testOrgID, Version: all[0].Version,
	})
	s.True(errs.IsForbiddenError(err), "expected forbidden, got %v", err)
}

// The legacy PRODUCT_CHECK_METADATA broker round-trip is now a local join:
// a UOM referenced by a product is reported in use and is locked down.
func (s *MetadataSuite) TestInUse_BlocksUpdateAndDelete() {
	created, err := s.cmd.CreateMetadata(s.Ctx, domain.CreateMetadataInput{
		OrgID: testOrgID, Vi: "hộp", En: "box", Type: domain.TypeProductUOM,
	})
	s.Require().NoError(err)

	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO products (id, org_id, name, uom) VALUES ($1, $2, $3, $4)`,
		"prod-1", testOrgID, "Widget", "box")
	s.Require().NoError(err)

	got, err := s.qry.GetMetadata(s.Ctx, created.ID, testOrgID)
	s.Require().NoError(err)
	s.True(got.IsUsed)

	_, err = s.cmd.UpdateMetadata(s.Ctx, domain.UpdateMetadataInput{
		ID: created.ID, OrgID: testOrgID, Vi: "thùng", En: "carton", Version: created.Version,
	})
	s.True(errs.IsForbiddenError(err), "expected forbidden, got %v", err)

	err = s.cmd.DeleteMetadata(s.Ctx, domain.DeleteMetadataInput{
		ID: created.ID, OrgID: testOrgID, Version: created.Version,
	})
	s.True(errs.IsForbiddenError(err), "expected forbidden, got %v", err)
}
