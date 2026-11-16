//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type LocationSuite struct {
	testutil.DBSuite
	qry *Query
}

func TestLocationSuite(t *testing.T) {
	suite.Run(t, new(LocationSuite))
}

func (s *LocationSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *LocationSuite) SetupTest() {
	s.DBSuite.SetupTest()
	// Children first: wards -> districts -> provinces (FK order).
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE wards, districts, provinces CASCADE`)
	s.Require().NoError(err)

	s.qry = NewQuery(s.Pool, locationdb.New())
	s.seed()
}

// seed loads a miniature division tree. The real catalog is loaded by the data
// migration, not by this service.
func (s *LocationSuite) seed() {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO provinces (id, name, slug, lat, long, third_party_logistic)
		 VALUES ('01', 'Hà Nội', 'ha-noi', 21.03, 105.85, '{"ghn":{"code":"201"}}'),
		        ('79', 'Hồ Chí Minh', 'ho-chi-minh', 10.82, 106.63, NULL)`)
	s.Require().NoError(err)

	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO districts (id, parent_code, name)
		 VALUES ('001', '01', 'Ba Đình'), ('002', '01', 'Hoàn Kiếm'), ('760', '79', 'Quận 1')`)
	s.Require().NoError(err)

	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO wards (id, parent_code, name)
		 VALUES ('00001', '001', 'Phúc Xá'), ('00004', '001', 'Trúc Bạch'), ('00037', '002', 'Hàng Bạc')`)
	s.Require().NoError(err)
}

func (s *LocationSuite) TestListProvinces_SortedByName() {
	out, err := s.qry.ListProvinces(s.Ctx)
	s.Require().NoError(err)
	s.Require().Len(out, 2)
	s.Equal("Hà Nội", out[0].Name)
	s.Equal("Hồ Chí Minh", out[1].Name)
}

func (s *LocationSuite) TestListProvinces_CarriesThirdPartyLogisticJSON() {
	out, err := s.qry.ListProvinces(s.Ctx)
	s.Require().NoError(err)
	s.JSONEq(`{"ghn":{"code":"201"}}`, string(out[0].ThirdPartyLogistic))
	s.Nil(out[1].ThirdPartyLogistic)
}

func (s *LocationSuite) TestListDistricts_ScopedToProvince() {
	out, err := s.qry.ListDistricts(s.Ctx, "01")
	s.Require().NoError(err)
	s.Require().Len(out, 2)
	s.Equal("Ba Đình", out[0].Name)
	s.Equal("Hoàn Kiếm", out[1].Name)

	out, err = s.qry.ListDistricts(s.Ctx, "79")
	s.Require().NoError(err)
	s.Require().Len(out, 1)
	s.Equal("Quận 1", out[0].Name)
}

func (s *LocationSuite) TestListDistricts_UnknownProvinceReturnsEmpty() {
	out, err := s.qry.ListDistricts(s.Ctx, "does-not-exist")
	s.Require().NoError(err)
	s.Empty(out)
}

func (s *LocationSuite) TestListWards_ScopedToDistrict() {
	out, err := s.qry.ListWards(s.Ctx, "001")
	s.Require().NoError(err)
	s.Require().Len(out, 2)
	s.Equal("Phúc Xá", out[0].Name)
	s.Equal("Trúc Bạch", out[1].Name)
}

func (s *LocationSuite) TestListWards_UnknownDistrictReturnsEmpty() {
	out, err := s.qry.ListWards(s.Ctx, "does-not-exist")
	s.Require().NoError(err)
	s.Empty(out)
}

// The hierarchy is enforced by real foreign keys, so an orphan row is
// rejected rather than silently stored.
func (s *LocationSuite) TestHierarchy_RejectsOrphanDistrict() {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO districts (id, parent_code, name) VALUES ('999', 'no-such-province', 'Orphan')`)
	s.Error(err)
}
