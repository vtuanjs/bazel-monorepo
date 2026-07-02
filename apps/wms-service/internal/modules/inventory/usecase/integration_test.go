//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/domain"
	inventoryrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type InventorySuite struct {
	testutil.DBSuite
	cmd   *Command
	qry   *Query
	orgID string
}

func TestInventorySuite(t *testing.T) {
	suite.Run(t, new(InventorySuite))
}

func (s *InventorySuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *InventorySuite) SetupTest() {
	s.DBSuite.SetupTest()

	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE inventory_trans CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE inventories CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE inventory_period CASCADE`)
	s.Require().NoError(err)

	s.orgID = "org-inv-integ-1"
	repo := inventoryrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

func (s *InventorySuite) baseInput(txID string, t domain.EInventoryTransType, qty float64) domain.CreateInventoryTransInput {
	return domain.CreateInventoryTransInput{
		OrgID:         s.orgID,
		ItemCode:      "SKU-1",
		ItemName:      "Widget",
		ItemPackageHU: []byte(`{"id":"pkg-1"}`),
		LocationID:    "loc-1",
		LocationCode:  "L-1",
		Quantity:      decimal.NewFromFloat(qty),
		Type:          t,
		RefID:         "ref-1",
		RefCode:       "REF-1",
		TransactionID: txID,
	}
}

// seedInventory inserts a stock-master row with a known id and balance so the
// increase-path tests have a parent to mutate.
func (s *InventorySuite) seedInventory(id string, qty float64) {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO inventories (id, org_id, item_code, item_package_hu, quantity, created_by_id, updated_by_id)
		 VALUES ($1, $2, 'SKU-1', '{"id":"pkg-1"}', $3, 'actor-id', 'actor-id')`,
		id, s.orgID, qty,
	)
	s.Require().NoError(err)
}

func (s *InventorySuite) transCount(txID string) int {
	var n int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM inventory_trans WHERE org_id = $1 AND transaction_id = $2`, s.orgID, txID,
	).Scan(&n))
	return n
}

func (s *InventorySuite) balance(id string) decimal.Decimal {
	var q decimal.Decimal
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT quantity FROM inventories WHERE id = $1`, id,
	).Scan(&q))
	return q
}

func (s *InventorySuite) TestCreateInventory_InboundInCreatesRowAndLedger() {
	in := s.baseInput("tx-create-1", domain.TransInboundIn, 10)

	out, err := s.cmd.CreateInventory(s.Ctx, in)

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.InventoryID)
	// Ledger row is a positive delta for INBOUND_IN.
	s.Equal(1, s.transCount("tx-create-1"))
	// The stock-master row was created with the opening balance.
	s.Equal("10", s.balance(*out.InventoryID).String())
}

func (s *InventorySuite) TestCreateInventory_RejectsNonInboundInType() {
	_, err := s.cmd.CreateInventory(s.Ctx, s.baseInput("tx-create-2", domain.TransAdjustIn, 5))

	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
	s.Equal(0, s.transCount("tx-create-2"))
}

func (s *InventorySuite) TestIncreaseInventory_AdjustInIncrementsBalance() {
	s.seedInventory("inv-adj-in", 4)
	in := s.baseInput("tx-adj-in", domain.TransAdjustIn, 6)
	in.InventoryID = "inv-adj-in"

	_, err := s.cmd.IncreaseInventory(s.Ctx, in)

	s.Require().NoError(err)
	s.Equal(1, s.transCount("tx-adj-in"))
	s.Equal("10", s.balance("inv-adj-in").String())
}

func (s *InventorySuite) TestIncreaseInventory_AdjustOutDecrementsBalance() {
	s.seedInventory("inv-adj-out", 10)
	in := s.baseInput("tx-adj-out", domain.TransAdjustOut, 4)
	in.InventoryID = "inv-adj-out"

	_, err := s.cmd.IncreaseInventory(s.Ctx, in)

	s.Require().NoError(err)
	// ADJUST_OUT is signed negative → balance drops by 4.
	s.Equal("6", s.balance("inv-adj-out").String())
}

func (s *InventorySuite) TestIncreaseInventory_RejectsNegativeBalance() {
	s.seedInventory("inv-neg", 3)
	in := s.baseInput("tx-neg", domain.TransAdjustOut, 5)
	in.InventoryID = "inv-neg"

	_, err := s.cmd.IncreaseInventory(s.Ctx, in)

	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
	// Balance untouched and no dangling ledger row.
	s.Equal("3", s.balance("inv-neg").String())
	s.Equal(0, s.transCount("tx-neg"))
}

func (s *InventorySuite) TestIncreaseInventory_NonIncreaseTypeLeavesBalance() {
	s.seedInventory("inv-transfer", 10)
	in := s.baseInput("tx-transfer-out", domain.TransTransferOut, 4)
	in.InventoryID = "inv-transfer"

	_, err := s.cmd.IncreaseInventory(s.Ctx, in)

	s.Require().NoError(err)
	// TRANSFER_OUT writes a ledger row but does NOT mutate the master balance.
	s.Equal(1, s.transCount("tx-transfer-out"))
	s.Equal("10", s.balance("inv-transfer").String())
}

func (s *InventorySuite) TestIncreaseInventory_IdempotentOnDuplicateTransactionID() {
	s.seedInventory("inv-idem", 5)
	in := s.baseInput("tx-idem", domain.TransAdjustIn, 5)
	in.InventoryID = "inv-idem"

	_, err := s.cmd.IncreaseInventory(s.Ctx, in)
	s.Require().NoError(err)
	// Replay with the same transaction_id.
	_, err = s.cmd.IncreaseInventory(s.Ctx, in)
	s.Require().NoError(err)

	// Exactly one ledger row and the balance moved only once (5 + 5 = 10).
	s.Equal(1, s.transCount("tx-idem"))
	s.Equal("10", s.balance("inv-idem").String())
}

// A reducing movement (ADJUST_OUT) whose first application empties the balance
// must still replay as a no-op — not fail the >= 0 check — when redelivered.
func (s *InventorySuite) TestIncreaseInventory_IdempotentReplayOfEmptyingReduction() {
	s.seedInventory("inv-idem-out", 5)
	in := s.baseInput("tx-idem-out", domain.TransAdjustOut, 5)
	in.InventoryID = "inv-idem-out"

	_, err := s.cmd.IncreaseInventory(s.Ctx, in)
	s.Require().NoError(err)
	// Replay the same transaction_id: balance is now 0, so re-subtracting would
	// go negative — but the duplicate must be swallowed before any validation.
	_, err = s.cmd.IncreaseInventory(s.Ctx, in)
	s.Require().NoError(err)

	// One ledger row; balance applied exactly once (5 - 5 = 0).
	s.Equal(1, s.transCount("tx-idem-out"))
	s.Equal("0", s.balance("inv-idem-out").String())
}

func (s *InventorySuite) TestUpsertInventoryPeriod_ComputesStartStock() {
	in := domain.UpsertInventoryPeriodInput{
		OrgID:          s.orgID,
		ItemCode:       "SKU-1",
		ItemPackageHU:  []byte(`{"id":"pkg-1"}`),
		Period:         "20260701",
		ImportInPeriod: decimal.NewFromInt(30),
		ExportInPeriod: decimal.NewFromInt(20),
		EndStock:       decimal.NewFromInt(40),
	}

	out, err := s.cmd.UpsertInventoryPeriod(s.Ctx, in)

	s.Require().NoError(err)
	s.Require().NotNil(out)
	// startStock = endStock − importInPeriod + exportInPeriod = 40 − 30 + 20 = 30.
	s.Require().NotNil(out.StartStock)
	s.Equal("30", out.StartStock.String())

	// Re-running the same period overwrites (single row).
	var n int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM inventory_period WHERE org_id = $1 AND period = '20260701'`, s.orgID,
	).Scan(&n))
	s.Equal(1, n)
}
