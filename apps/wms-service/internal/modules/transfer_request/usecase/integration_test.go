//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/suite"

	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	inventoryrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository"
	inventoryusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/domain"
	transferrequestrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository"
	transferdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

const testOrgID = "org-transfer-test"

type TransferRequestSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
	inv *inventoryusecase.Command
}

func TestTransferRequestSuite(t *testing.T) {
	suite.Run(t, new(TransferRequestSuite))
}

func (s *TransferRequestSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *TransferRequestSuite) SetupTest() {
	s.DBSuite.SetupTest()

	for _, tbl := range []string{"transfer_request_items", "transfer_requests", "inventory_trans", "inventories", "counters"} {
		_, err := s.Tx.Exec(s.Ctx, `TRUNCATE `+tbl+` CASCADE`)
		s.Require().NoError(err)
	}

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	invRepo := inventoryrepo.NewPostgres(s.Pool)
	s.inv = inventoryusecase.NewCommand(s.Pool, invRepo)

	trRepo := transferrequestrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, trRepo, counterCmd, s.inv)
	s.qry = NewQuery(s.Pool, transferdb.New())
}

func (s *TransferRequestSuite) seedInventory(id string, qty float64) {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO inventories (id, org_id, item_code, item_package_hu, quantity, created_by_id, updated_by_id)
		 VALUES ($1, $2, 'SKU-1', '{"id":"pkg-1"}', $3, 'actor-id', 'actor-id')`,
		id, testOrgID, qty,
	)
	s.Require().NoError(err)
}

func (s *TransferRequestSuite) balance(id string) decimal.Decimal {
	var q decimal.Decimal
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT quantity FROM inventories WHERE id = $1`, id).Scan(&q))
	return q
}

func (s *TransferRequestSuite) transRows(refID string) []struct {
	Type         string
	LocationCode *string
} {
	rows, err := s.Tx.Query(s.Ctx,
		`SELECT type, location_code FROM inventory_trans WHERE org_id = $1 AND ref_id = $2 ORDER BY type`,
		testOrgID, refID,
	)
	s.Require().NoError(err)
	defer rows.Close()

	var out []struct {
		Type         string
		LocationCode *string
	}
	for rows.Next() {
		var r struct {
			Type         string
			LocationCode *string
		}
		s.Require().NoError(rows.Scan(&r.Type, &r.LocationCode))
		out = append(out, r)
	}
	return out
}

func (s *TransferRequestSuite) TestCreateTransferRequest_MovesStockBetweenLocationsWithoutChangingBalance() {
	s.seedInventory("inv-1", 10)

	qty := decimal.NewFromInt(4)
	itemCode := "SKU-1"
	out, err := s.cmd.CreateTransferRequest(s.Ctx, domain.CreateTransferRequestInput{
		OrgID:  testOrgID,
		Remark: val.PtrStr("move to zone B"),
		Items: []domain.CreateTransferRequestItemInput{
			{
				ItemCode:     &itemCode,
				Quantity:     &qty,
				FromLocation: []byte(`{"id":"loc-a","code":"A"}`),
				ToLocation:   []byte(`{"id":"loc-b","code":"B"}`),
				InventoryID:  "inv-1",
			},
		},
	})

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.ID)
	s.Contains(out.Code, "TRF")
	s.Len(out.Items, 1)

	// Header + item persisted.
	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM transfer_requests WHERE id = $1`, out.ID).Scan(&count))
	s.Equal(1, count)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM transfer_request_items WHERE transfer_request_id = $1`, out.ID).Scan(&count))
	s.Equal(1, count)

	// Exactly 2 ledger rows per item: TRANSFER_OUT (from) + TRANSFER_IN (to).
	rows := s.transRows(out.ID)
	s.Require().Len(rows, 2)
	s.Equal("TRANSFER_IN", rows[0].Type)
	s.Require().NotNil(rows[0].LocationCode)
	s.Equal("B", *rows[0].LocationCode)
	s.Equal("TRANSFER_OUT", rows[1].Type)
	s.Require().NotNil(rows[1].LocationCode)
	s.Equal("A", *rows[1].LocationCode)

	// Transfers never mutate the org-wide balance.
	s.Equal("10", s.balance("inv-1").String())
}

func (s *TransferRequestSuite) TestCreateTransferRequest_MultipleItems_EmitsTwoLedgerRowsEach() {
	s.seedInventory("inv-2", 20)

	qty1 := decimal.NewFromInt(3)
	qty2 := decimal.NewFromInt(7)
	out, err := s.cmd.CreateTransferRequest(s.Ctx, domain.CreateTransferRequestInput{
		OrgID: testOrgID,
		Items: []domain.CreateTransferRequestItemInput{
			{
				Quantity:     &qty1,
				FromLocation: []byte(`{"id":"loc-a","code":"A"}`),
				ToLocation:   []byte(`{"id":"loc-b","code":"B"}`),
				InventoryID:  "inv-2",
			},
			{
				Quantity:     &qty2,
				FromLocation: []byte(`{"id":"loc-b","code":"B"}`),
				ToLocation:   []byte(`{"id":"loc-c","code":"C"}`),
				InventoryID:  "inv-2",
			},
		},
	})

	s.Require().NoError(err)
	s.Len(out.Items, 2)

	rows := s.transRows(out.ID)
	s.Len(rows, 4)
	s.Equal("20", s.balance("inv-2").String())
}

func (s *TransferRequestSuite) TestGetTransferRequest_ReturnsItems() {
	s.seedInventory("inv-get", 10)
	qty := decimal.NewFromInt(1)
	itemCode := "SKU-1"
	created, err := s.cmd.CreateTransferRequest(s.Ctx, domain.CreateTransferRequestInput{
		OrgID: testOrgID,
		Items: []domain.CreateTransferRequestItemInput{
			{
				ItemCode:     &itemCode,
				Quantity:     &qty,
				FromLocation: []byte(`{"id":"loc-a","code":"A"}`),
				ToLocation:   []byte(`{"id":"loc-b","code":"B"}`),
				InventoryID:  "inv-get",
			},
		},
	})
	s.Require().NoError(err)

	got, err := s.qry.GetTransferRequest(s.Ctx, created.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(created.ID, got.ID)
	s.Require().Len(got.Items, 1)
	s.Equal("SKU-1", got.Items[0].ItemCode)
	s.Equal("inv-get", got.Items[0].InventoryID)
}

func (s *TransferRequestSuite) TestGetTransferRequest_NotFound() {
	got, err := s.qry.GetTransferRequest(s.Ctx, "missing-id", testOrgID)
	s.Require().Error(err)
	s.Nil(got)
}

func (s *TransferRequestSuite) TestListTransferRequests_ReturnsPaginated() {
	s.seedInventory("inv-list", 100)
	qty := decimal.NewFromInt(1)
	for i := 0; i < 3; i++ {
		_, err := s.cmd.CreateTransferRequest(s.Ctx, domain.CreateTransferRequestInput{
			OrgID: testOrgID,
			Items: []domain.CreateTransferRequestItemInput{
				{
					Quantity:     &qty,
					FromLocation: []byte(`{"id":"loc-a","code":"A"}`),
					ToLocation:   []byte(`{"id":"loc-b","code":"B"}`),
					InventoryID:  "inv-list",
				},
			},
		})
		s.Require().NoError(err)
	}

	list, total, err := s.qry.ListTransferRequests(s.Ctx, domain.ListTransferRequestsInput{
		OrgID:  testOrgID,
		Limit:  10,
		Offset: 0,
	})
	s.Require().NoError(err)
	s.Equal(int32(3), total)
	s.Len(list, 3)
	s.Len(list[0].Items, 1)
}
