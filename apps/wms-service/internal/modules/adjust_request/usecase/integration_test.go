//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/domain"
	adjustrequestrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository"
	adjustdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	inventoryrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository"
	inventoryusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

const testOrgID = "org-adjust-test"

type AdjustRequestSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
	inv *inventoryusecase.Command
}

func TestAdjustRequestSuite(t *testing.T) {
	suite.Run(t, new(AdjustRequestSuite))
}

func (s *AdjustRequestSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *AdjustRequestSuite) SetupTest() {
	s.DBSuite.SetupTest()

	for _, tbl := range []string{"adjust_request_items", "adjust_requests", "inventory_trans", "inventories", "counters"} {
		_, err := s.Tx.Exec(s.Ctx, `TRUNCATE `+tbl+` CASCADE`)
		s.Require().NoError(err)
	}

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	invRepo := inventoryrepo.NewPostgres(s.Pool)
	s.inv = inventoryusecase.NewCommand(s.Pool, invRepo)

	arRepo := adjustrequestrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, arRepo, counterCmd, s.inv)
	s.qry = NewQuery(s.Pool, adjustdb.New())
}

func (s *AdjustRequestSuite) seedInventory(id string, qty float64) {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO inventories (id, org_id, item_code, item_package_hu, quantity, created_by_id, updated_by_id)
		 VALUES ($1, $2, 'SKU-1', '{"id":"pkg-1"}', $3, 'actor-id', 'actor-id')`,
		id, testOrgID, qty,
	)
	s.Require().NoError(err)
}

func (s *AdjustRequestSuite) balance(id string) decimal.Decimal {
	var q decimal.Decimal
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT quantity FROM inventories WHERE id = $1`, id).Scan(&q))
	return q
}

func (s *AdjustRequestSuite) transCount(refID string) int {
	var n int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM inventory_trans WHERE org_id = $1 AND ref_id = $2`, testOrgID, refID,
	).Scan(&n))
	return n
}

func (s *AdjustRequestSuite) TestCreateAdjustRequest_MultipleItems_EmitsLedgerAndUpdatesBalance() {
	s.seedInventory("inv-1", 10)
	s.seedInventory("inv-2", 5)

	out, err := s.cmd.CreateAdjustRequest(s.Ctx, domain.CreateAdjustRequestInput{
		OrgID:  testOrgID,
		Remark: val.PtrStr("stock count correction"),
		Items: []domain.CreateAdjustRequestItemInput{
			{
				Code:           "SKU-1",
				PackageHU:      []byte(`{"id":"pkg-1"}`),
				Location:       []byte(`{"code":"L-1"}`),
				AdjustType:     domain.AdjustTypeIn,
				AdjustQuantity: decimal.NewFromInt(6),
				Reason:         domain.ReasonDataEntryError,
				InventoryID:    "inv-1",
			},
			{
				Code:           "SKU-1",
				PackageHU:      []byte(`{"id":"pkg-1"}`),
				Location:       []byte(`{"code":"L-2"}`),
				AdjustType:     domain.AdjustTypeOut,
				AdjustQuantity: decimal.NewFromInt(3),
				Reason:         domain.ReasonSeriousDamage,
				InventoryID:    "inv-2",
			},
		},
	})

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.ID)
	s.Contains(out.Code, "ADJ")
	s.Len(out.Items, 2)

	// Header + items persisted.
	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM adjust_requests WHERE id = $1`, out.ID).Scan(&count))
	s.Equal(1, count)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM adjust_request_items WHERE adjust_request_id = $1`, out.ID).Scan(&count))
	s.Equal(2, count)

	// One inventory_trans per item, correctly signed, and balances updated.
	s.Equal(2, s.transCount(out.ID))
	s.Equal("16", s.balance("inv-1").String()) // 10 + 6
	s.Equal("2", s.balance("inv-2").String())  // 5 - 3
}

func (s *AdjustRequestSuite) TestCreateAdjustRequest_RejectsNegativeBalance() {
	s.seedInventory("inv-neg", 2)

	_, err := s.cmd.CreateAdjustRequest(s.Ctx, domain.CreateAdjustRequestInput{
		OrgID: testOrgID,
		Items: []domain.CreateAdjustRequestItemInput{
			{
				Code:           "SKU-1",
				PackageHU:      []byte(`{"id":"pkg-1"}`),
				Location:       []byte(`{"code":"L-1"}`),
				AdjustType:     domain.AdjustTypeOut,
				AdjustQuantity: decimal.NewFromInt(5),
				Reason:         domain.ReasonOther,
				InventoryID:    "inv-neg",
			},
		},
	})

	s.Require().Error(err)
	// The balance-mutating validation runs before the ledger write, so the
	// balance is left untouched and no ledger row is created for this item.
	// (Whether the already-inserted header/item rows also roll back depends on
	// transaction.WithTx opening a real transaction, which it doesn't when the
	// caller — here, the test's own per-test tx — already has one ambient; in
	// production, with no ambient tx, the whole call rolls back atomically.)
	s.Equal("2", s.balance("inv-neg").String())
}

func (s *AdjustRequestSuite) TestGetAdjustRequest_ReturnsItems() {
	s.seedInventory("inv-get", 10)
	created, err := s.cmd.CreateAdjustRequest(s.Ctx, domain.CreateAdjustRequestInput{
		OrgID: testOrgID,
		Items: []domain.CreateAdjustRequestItemInput{
			{
				Code:           "SKU-1",
				PackageHU:      []byte(`{"id":"pkg-1"}`),
				Location:       []byte(`{"code":"L-1"}`),
				AdjustType:     domain.AdjustTypeIn,
				AdjustQuantity: decimal.NewFromInt(1),
				Reason:         domain.ReasonOther,
				InventoryID:    "inv-get",
			},
		},
	})
	s.Require().NoError(err)

	got, err := s.qry.GetAdjustRequest(s.Ctx, created.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(created.ID, got.ID)
	s.Require().Len(got.Items, 1)
	s.Equal("SKU-1", got.Items[0].Code)
	s.Equal("ADJUST_IN", got.Items[0].AdjustType)
	s.Equal("inv-get", got.Items[0].InventoryID)
}

func (s *AdjustRequestSuite) TestGetAdjustRequest_NotFound() {
	got, err := s.qry.GetAdjustRequest(s.Ctx, "missing-id", testOrgID)
	s.Require().Error(err)
	s.Nil(got)
}

func (s *AdjustRequestSuite) TestListAdjustRequests_ReturnsPaginated() {
	s.seedInventory("inv-list", 100)
	for i := 0; i < 3; i++ {
		_, err := s.cmd.CreateAdjustRequest(s.Ctx, domain.CreateAdjustRequestInput{
			OrgID: testOrgID,
			Items: []domain.CreateAdjustRequestItemInput{
				{
					Code:           "SKU-1",
					PackageHU:      []byte(`{"id":"pkg-1"}`),
					Location:       []byte(`{"code":"L-1"}`),
					AdjustType:     domain.AdjustTypeOut,
					AdjustQuantity: decimal.NewFromInt(1),
					Reason:         domain.ReasonOther,
					InventoryID:    "inv-list",
				},
			},
		})
		s.Require().NoError(err)
	}

	list, total, err := s.qry.ListAdjustRequests(s.Ctx, domain.ListAdjustRequestsInput{
		OrgID:  testOrgID,
		Limit:  10,
		Offset: 0,
	})
	s.Require().NoError(err)
	s.Equal(int32(3), total)
	s.Len(list, 3)
	s.Len(list[0].Items, 1)
}
