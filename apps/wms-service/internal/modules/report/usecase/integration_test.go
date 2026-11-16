//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/domain"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-report-test"

type ReportSuite struct {
	testutil.DBSuite
	qry *Query
}

func TestReportSuite(t *testing.T) {
	suite.Run(t, new(ReportSuite))
}

func (s *ReportSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *ReportSuite) SetupTest() {
	s.DBSuite.SetupTest()

	for _, tbl := range []string{"inventory_trans", "inventories"} {
		_, err := s.Tx.Exec(s.Ctx, `TRUNCATE `+tbl+` CASCADE`)
		s.Require().NoError(err)
	}

	s.qry = NewQuery(s.Pool, reportdb.New())
}

func (s *ReportSuite) seedInventory(id, itemCode string, qty float64, expiry, received *time.Time) {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO inventories (id, org_id, item_code, item_name, quantity, volume, weight,
		                          item_expiry_date, item_received_date, created_by_id, updated_by_id)
		 VALUES ($1, $2, $3, 'Widget', $4, 1.5, 2.5, $5, $6, 'actor-id', 'actor-id')`,
		id, testOrgID, itemCode, qty, expiry, received,
	)
	s.Require().NoError(err)
}

func (s *ReportSuite) seedTrans(id, itemCode, transType string, qty float64) {
	s.seedTransAt(id, itemCode, transType, qty, time.Now())
}

// seedTransAt inserts a ledger row with an explicit created_at so ordering
// assertions don't depend on two rows landing in the same DB clock tick.
func (s *ReportSuite) seedTransAt(id, itemCode, transType string, qty float64, createdAt time.Time) {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO inventory_trans (id, org_id, item_code, quantity, type, transaction_id, created_at, created_by_id, updated_by_id)
		 VALUES ($1, $2, $3, $4, $5, $1, $6, 'actor-id', 'actor-id')`,
		id, testOrgID, itemCode, qty, transType, createdAt,
	)
	s.Require().NoError(err)
}

func (s *ReportSuite) TestOnHand_ReturnsPaginatedBalances() {
	s.seedInventory("inv-1", "SKU-1", 10, nil, nil)
	s.seedInventory("inv-2", "SKU-2", 20, nil, nil)

	out, total, err := s.qry.OnHand(s.Ctx, domain.Filter{OrgID: testOrgID, Limit: 20})
	s.Require().NoError(err)
	s.Equal(int32(2), total)
	s.Len(out, 2)
}

func (s *ReportSuite) TestOnHand_FiltersByItemCode() {
	s.seedInventory("inv-1", "SKU-1", 10, nil, nil)
	s.seedInventory("inv-2", "SKU-2", 20, nil, nil)

	itemCode := "SKU-1"
	out, total, err := s.qry.OnHand(s.Ctx, domain.Filter{OrgID: testOrgID, ItemCode: &itemCode, Limit: 20})
	s.Require().NoError(err)
	s.Equal(int32(1), total)
	s.Require().Len(out, 1)
	s.Equal("SKU-1", out[0].ItemCode)
}

func (s *ReportSuite) TestSummary_AggregatesTotalsPerItem() {
	s.seedInventory("inv-1", "SKU-1", 10, nil, nil)
	s.seedInventory("inv-2", "SKU-1", 5, nil, nil)
	s.seedInventory("inv-3", "SKU-2", 7, nil, nil)

	out, err := s.qry.Summary(s.Ctx, domain.Filter{OrgID: testOrgID})
	s.Require().NoError(err)
	s.Require().Len(out, 2)

	totals := map[string]float64{}
	for _, row := range out {
		totals[row.ItemCode] = row.TotalQuantity
	}
	s.Equal(15.0, totals["SKU-1"])
	s.Equal(7.0, totals["SKU-2"])
}

func (s *ReportSuite) TestStockInOut_SumsSignedQuantitiesPerItem() {
	// 3 rows for one item with known signed quantities: +10, +5, -4.
	s.seedTrans("trans-1", "SKU-1", "INBOUND_IN", 10)
	s.seedTrans("trans-2", "SKU-1", "ADJUST_IN", 5)
	s.seedTrans("trans-3", "SKU-1", "PICK", -4)

	out, err := s.qry.StockInOut(s.Ctx, domain.Filter{OrgID: testOrgID})
	s.Require().NoError(err)
	s.Require().Len(out, 1)
	s.Equal("SKU-1", out[0].ItemCode)
	s.Equal(15.0, out[0].TotalIn)
	s.Equal(-4.0, out[0].TotalOut)
}

func (s *ReportSuite) TestExpiryDate_OrdersByExpiryAscendingAndExcludesNulls() {
	now := time.Now().UTC().Truncate(time.Second)
	soon := now.Add(24 * time.Hour)
	later := now.Add(72 * time.Hour)

	s.seedInventory("inv-null", "SKU-1", 1, nil, nil) // excluded: no expiry
	s.seedInventory("inv-later", "SKU-1", 2, &later, nil)
	s.seedInventory("inv-soon", "SKU-1", 3, &soon, nil)

	out, total, err := s.qry.ExpiryDate(s.Ctx, domain.Filter{OrgID: testOrgID, Limit: 20})
	s.Require().NoError(err)
	s.Equal(int32(2), total)
	s.Require().Len(out, 2)
	s.Equal("inv-soon", out[0].ID)
	s.Equal("inv-later", out[1].ID)
}

func (s *ReportSuite) TestTransaction_OrdersByCreatedAtDescending() {
	now := time.Now()
	s.seedTransAt("trans-1", "SKU-1", "INBOUND_IN", 10, now.Add(-time.Minute))
	s.seedTransAt("trans-2", "SKU-1", "PICK", -2, now)

	out, total, err := s.qry.Transaction(s.Ctx, domain.Filter{OrgID: testOrgID, Limit: 20})
	s.Require().NoError(err)
	s.Equal(int32(2), total)
	s.Require().Len(out, 2)
	// Most recently inserted row first.
	s.Equal("trans-2", out[0].ID)
}

func (s *ReportSuite) TestTransaction_FiltersByType() {
	s.seedTrans("trans-1", "SKU-1", "INBOUND_IN", 10)
	s.seedTrans("trans-2", "SKU-1", "PICK", -2)

	pick := "PICK"
	out, total, err := s.qry.Transaction(s.Ctx, domain.Filter{OrgID: testOrgID, Type: &pick, Limit: 20})
	s.Require().NoError(err)
	s.Equal(int32(1), total)
	s.Require().Len(out, 1)
	s.Equal("trans-2", out[0].ID)
}

func (s *ReportSuite) TestItemHistory_RequiresItemCode() {
	out, total, err := s.qry.ItemHistory(s.Ctx, domain.Filter{OrgID: testOrgID})
	s.Require().Error(err)
	s.Nil(out)
	s.Equal(int32(0), total)
}

func (s *ReportSuite) TestItemHistory_ReturnsOnlyMatchingItem() {
	s.seedTrans("trans-1", "SKU-1", "INBOUND_IN", 10)
	s.seedTrans("trans-2", "SKU-2", "INBOUND_IN", 5)

	itemCode := "SKU-1"
	out, total, err := s.qry.ItemHistory(s.Ctx, domain.Filter{OrgID: testOrgID, ItemCode: &itemCode, Limit: 20})
	s.Require().NoError(err)
	s.Equal(int32(1), total)
	s.Require().Len(out, 1)
	s.Equal("trans-1", out[0].ID)
}
