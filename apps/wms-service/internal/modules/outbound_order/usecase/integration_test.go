//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	attachmentsrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository"
	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/domain"
	outboundorderrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository"
	outbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOutboundOrgID = "org-outbound-test"

type OutboundOrderSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestOutboundOrderSuite(t *testing.T) {
	suite.Run(t, new(OutboundOrderSuite))
}

func (s *OutboundOrderSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *OutboundOrderSuite) SetupTest() {
	s.DBSuite.SetupTest()

	for _, tbl := range []string{"outbound_order_items", "outbound_orders", "attachments", "counters"} {
		_, err := s.Tx.Exec(s.Ctx, `TRUNCATE `+tbl+` CASCADE`)
		s.Require().NoError(err)
	}

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	attachRepo := attachmentsrepo.NewPostgres()

	repo := outboundorderrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo, counterCmd, attachRepo)
	s.qry = NewQuery(s.Pool, outbounddb.New())
}

func (s *OutboundOrderSuite) createBasicInput() domain.CreateOutboundOrderInput {
	return domain.CreateOutboundOrderInput{
		OrgID:         testOutboundOrgID,
		WarehouseCode: "WH-1",
		General:       []byte(`{}`),
		Items: []domain.CreateOutboundOrderItemInput{
			{Code: outStrPtr("SKU-1"), Name: outStrPtr("Item 1")},
			{Code: outStrPtr("SKU-2"), Name: outStrPtr("Item 2")},
		},
	}
}

func outStrPtr(s string) *string { return &s }

func (s *OutboundOrderSuite) TestCreateOutboundOrder_WithItemsAndAttachments_Persists() {
	in := s.createBasicInput()
	in.Attachments = []domain.AttachmentItemInput{
		{URL: "https://example.com/a.pdf", Name: "a.pdf"},
	}

	out, err := s.cmd.CreateOutboundOrder(s.Ctx, in)
	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.ID)
	s.Contains(out.Code, "OUT")
	s.Equal(string(domain.OutboundStatusNew), out.WMSStatus)

	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM outbound_orders WHERE id = $1`, out.ID).Scan(&count))
	s.Equal(1, count)

	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM outbound_order_items WHERE outbound_order_id = $1`, out.ID).Scan(&count))
	s.Equal(2, count)

	var attCount int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM attachments WHERE org_id = $1 AND ref_id = $2 AND ref_type = 'OUTBOUND_ORDER'`,
		testOutboundOrgID, out.ID,
	).Scan(&attCount))
	s.Equal(1, attCount)
}

func (s *OutboundOrderSuite) TestCreateFromBatchOrder_SetsBatchOrderID() {
	in := s.createBasicInput()
	batchID := "batch-1"
	in.BatchOrderID = &batchID
	batchOrderJSON := []byte(`{"id":"batch-1"}`)
	in.BatchOrder = &batchOrderJSON

	out, err := s.cmd.CreateFromBatchOrder(s.Ctx, in)
	s.Require().NoError(err)
	s.Equal(batchID, out.BatchOrderID)

	var gotBatchID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT batch_order_id FROM outbound_orders WHERE id = $1`, out.ID).Scan(&gotBatchID))
	s.Equal(batchID, gotBatchID)
}

func (s *OutboundOrderSuite) TestAcceptOutboundOrder_FromNew_Succeeds() {
	created, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	out, err := s.cmd.AcceptOutboundOrder(s.Ctx, created.ID, testOutboundOrgID, created.Version)
	s.Require().NoError(err)
	s.Equal(string(domain.OutboundStatusAccepted), out.WMSStatus)

	var status string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT wms_status FROM outbound_orders WHERE id = $1`, created.ID).Scan(&status))
	s.Equal(string(domain.OutboundStatusAccepted), status)
}

func (s *OutboundOrderSuite) TestAcceptOutboundOrder_RejectsFromOtherStatuses() {
	created, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	accepted, err := s.cmd.AcceptOutboundOrder(s.Ctx, created.ID, testOutboundOrgID, created.Version)
	s.Require().NoError(err)

	// Already ACCEPTED — accepting again must fail.
	_, err = s.cmd.AcceptOutboundOrder(s.Ctx, created.ID, testOutboundOrgID, accepted.Version)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
}

func (s *OutboundOrderSuite) TestCancelOutboundOrder_FromNewOrAccepted_Succeeds() {
	// From NEW.
	createdNew, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	out, err := s.cmd.CancelOutboundOrder(s.Ctx, createdNew.ID, testOutboundOrgID, createdNew.Version)
	s.Require().NoError(err)
	s.Equal(string(domain.OutboundStatusCancelled), out.WMSStatus)

	// From ACCEPTED.
	createdAccepted, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	accepted, err := s.cmd.AcceptOutboundOrder(s.Ctx, createdAccepted.ID, testOutboundOrgID, createdAccepted.Version)
	s.Require().NoError(err)
	out, err = s.cmd.CancelOutboundOrder(s.Ctx, createdAccepted.ID, testOutboundOrgID, accepted.Version)
	s.Require().NoError(err)
	s.Equal(string(domain.OutboundStatusCancelled), out.WMSStatus)
}

func (s *OutboundOrderSuite) TestCancelOutboundOrder_RejectsFromCancelled() {
	created, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	cancelled, err := s.cmd.CancelOutboundOrder(s.Ctx, created.ID, testOutboundOrgID, created.Version)
	s.Require().NoError(err)

	_, err = s.cmd.CancelOutboundOrder(s.Ctx, created.ID, testOutboundOrgID, cancelled.Version)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
}

func (s *OutboundOrderSuite) TestRetryUpdate_RejectsStaleVersion() {
	created, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	staleVersion := created.Version - 1
	if staleVersion < 0 {
		staleVersion = 999
	}
	_, err = s.cmd.AcceptOutboundOrder(s.Ctx, created.ID, testOutboundOrgID, staleVersion)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeConflictError))
}

func (s *OutboundOrderSuite) TestGetOutboundOrder_ReturnsHeaderWithItems() {
	created, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	got, err := s.qry.GetOutboundOrder(s.Ctx, created.ID, testOutboundOrgID)
	s.Require().NoError(err)
	s.Equal(created.ID, got.ID)
	s.Require().Len(got.Items, 2)
	s.Equal("SKU-1", got.Items[0].Code)
}

func (s *OutboundOrderSuite) TestGetOutboundOrder_NotFound() {
	got, err := s.qry.GetOutboundOrder(s.Ctx, "missing-id", testOutboundOrgID)
	s.Require().Error(err)
	s.Nil(got)
}

func (s *OutboundOrderSuite) TestListOutboundOrders_ReturnsPaginated() {
	for i := 0; i < 3; i++ {
		_, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
		s.Require().NoError(err)
	}

	list, total, err := s.qry.ListOutboundOrders(s.Ctx, domain.ListOutboundOrdersInput{
		OrgID:  testOutboundOrgID,
		Limit:  10,
		Offset: 0,
	})
	s.Require().NoError(err)
	s.Equal(int32(3), total)
	s.Len(list, 3)
}

func (s *OutboundOrderSuite) TestCountOutboundOrders_MatchesListFilter() {
	for i := 0; i < 2; i++ {
		_, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
		s.Require().NoError(err)
	}

	total, err := s.qry.CountOutboundOrders(s.Ctx, domain.ListOutboundOrdersInput{OrgID: testOutboundOrgID})
	s.Require().NoError(err)
	s.Equal(int32(2), total)
}

func (s *OutboundOrderSuite) TestAllOutboundOrders_ReturnsUnpaginatedList() {
	for i := 0; i < 2; i++ {
		_, err := s.cmd.CreateOutboundOrder(s.Ctx, s.createBasicInput())
		s.Require().NoError(err)
	}

	list, err := s.qry.AllOutboundOrders(s.Ctx, domain.ListOutboundOrdersInput{OrgID: testOutboundOrgID})
	s.Require().NoError(err)
	s.Len(list, 2)
}

func (s *OutboundOrderSuite) TestFilteringOptions_ReturnsStaticEnumLists() {
	wmsStatuses, sources := s.qry.FilteringOptions(s.Ctx)
	s.Contains(wmsStatuses, "NEW")
	s.Contains(wmsStatuses, "ACCEPTED")
	s.Contains(sources, "WMS")
	s.Contains(sources, "OMS")
}

func (s *OutboundOrderSuite) TestShippingCarriers_ReturnsStaticEnumList() {
	carriers := s.qry.ShippingCarriers(s.Ctx)
	s.Contains(carriers, "GHN")
	s.Len(carriers, 5)
}
