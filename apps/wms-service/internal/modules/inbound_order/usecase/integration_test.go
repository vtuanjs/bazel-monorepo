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
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/domain"
	inboundorderrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository"
	inbounddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-inbound-test"

type InboundOrderSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestInboundOrderSuite(t *testing.T) {
	suite.Run(t, new(InboundOrderSuite))
}

func (s *InboundOrderSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *InboundOrderSuite) SetupTest() {
	s.DBSuite.SetupTest()

	for _, tbl := range []string{"inbound_order_items", "inbound_orders", "attachments", "counters"} {
		_, err := s.Tx.Exec(s.Ctx, `TRUNCATE `+tbl+` CASCADE`)
		s.Require().NoError(err)
	}

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	attachRepo := attachmentsrepo.NewPostgres()

	repo := inboundorderrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo, counterCmd, attachRepo)
	s.qry = NewQuery(s.Pool, inbounddb.New())
}

func (s *InboundOrderSuite) createBasicInput() domain.CreateInboundOrderInput {
	return domain.CreateInboundOrderInput{
		OrgID:          testOrgID,
		WarehouseCode:  "WH-1",
		Warehouse:      []byte(`{"id":"wh-1","code":"WH-1"}`),
		Transporter:    []byte(`{"id":"trp-1","code":"TRP-1"}`),
		Transportation: []byte(`{"mode":"TRUCK"}`),
		General:        []byte(`{}`),
		Items: []domain.CreateInboundOrderItemInput{
			{
				Code: strPtr("SKU-1"),
				Name: strPtr("Item 1"),
			},
			{
				Code: strPtr("SKU-2"),
				Name: strPtr("Item 2"),
			},
		},
	}
}

func strPtr(s string) *string { return &s }

func (s *InboundOrderSuite) TestCreateInboundOrder_WithItemsAndAttachments_Persists() {
	in := s.createBasicInput()
	in.Attachments = []domain.AttachmentItemInput{
		{URL: "https://example.com/a.pdf", Name: "a.pdf"},
	}

	out, err := s.cmd.CreateInboundOrder(s.Ctx, in)
	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotEmpty(out.ID)
	s.Contains(out.Code, "INB")
	s.Equal(string(domain.InboundStatusNew), out.WMSStatus)

	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM inbound_orders WHERE id = $1`, out.ID).Scan(&count))
	s.Equal(1, count)

	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT COUNT(*) FROM inbound_order_items WHERE inbound_order_id = $1`, out.ID).Scan(&count))
	s.Equal(2, count)

	var attCount int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM attachments WHERE org_id = $1 AND ref_id = $2 AND ref_type = 'INBOUND_ORDER'`,
		testOrgID, out.ID,
	).Scan(&attCount))
	s.Equal(1, attCount)
}

func (s *InboundOrderSuite) TestAcceptInboundOrder_FromNew_Succeeds() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	out, err := s.cmd.AcceptInboundOrder(s.Ctx, created.ID, testOrgID, created.Version)
	s.Require().NoError(err)
	s.Equal(string(domain.InboundStatusAccepted), out.WMSStatus)

	var status string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT wms_status FROM inbound_orders WHERE id = $1`, created.ID).Scan(&status))
	s.Equal(string(domain.InboundStatusAccepted), status)
}

func (s *InboundOrderSuite) TestAcceptInboundOrder_RejectsFromOtherStatuses() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	accepted, err := s.cmd.AcceptInboundOrder(s.Ctx, created.ID, testOrgID, created.Version)
	s.Require().NoError(err)

	// Already ACCEPTED — accepting again must fail.
	_, err = s.cmd.AcceptInboundOrder(s.Ctx, created.ID, testOrgID, accepted.Version)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
}

func (s *InboundOrderSuite) TestCancelInboundOrder_FromNewOrAccepted_Succeeds() {
	// From NEW.
	createdNew, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	out, err := s.cmd.CancelInboundOrder(s.Ctx, createdNew.ID, testOrgID, createdNew.Version)
	s.Require().NoError(err)
	s.Equal(string(domain.InboundStatusCancelled), out.WMSStatus)

	// From ACCEPTED.
	createdAccepted, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	accepted, err := s.cmd.AcceptInboundOrder(s.Ctx, createdAccepted.ID, testOrgID, createdAccepted.Version)
	s.Require().NoError(err)
	out, err = s.cmd.CancelInboundOrder(s.Ctx, createdAccepted.ID, testOrgID, accepted.Version)
	s.Require().NoError(err)
	s.Equal(string(domain.InboundStatusCancelled), out.WMSStatus)
}

func (s *InboundOrderSuite) TestCancelInboundOrder_RejectsFromCompletedOrCancelled() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	accepted, err := s.cmd.AcceptInboundOrder(s.Ctx, created.ID, testOrgID, created.Version)
	s.Require().NoError(err)
	completed, err := s.cmd.CompleteInboundOrder(s.Ctx, created.ID, testOrgID, accepted.Version, domain.QCFullReceived)
	s.Require().NoError(err)

	_, err = s.cmd.CancelInboundOrder(s.Ctx, created.ID, testOrgID, completed.Version)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))

	// From CANCELLED.
	created2, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	cancelled, err := s.cmd.CancelInboundOrder(s.Ctx, created2.ID, testOrgID, created2.Version)
	s.Require().NoError(err)

	_, err = s.cmd.CancelInboundOrder(s.Ctx, created2.ID, testOrgID, cancelled.Version)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
}

func (s *InboundOrderSuite) TestCompleteInboundOrder_FromAccepted_SetsQCStatus() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)
	accepted, err := s.cmd.AcceptInboundOrder(s.Ctx, created.ID, testOrgID, created.Version)
	s.Require().NoError(err)

	out, err := s.cmd.CompleteInboundOrder(s.Ctx, created.ID, testOrgID, accepted.Version, domain.QCInsufficientDamaged)
	s.Require().NoError(err)
	s.Equal(string(domain.InboundStatusCompleted), out.WMSStatus)
	s.Equal(string(domain.QCInsufficientDamaged), out.QCStatus)

	var status, qc string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx, `SELECT wms_status, qc_status FROM inbound_orders WHERE id = $1`, created.ID).Scan(&status, &qc))
	s.Equal(string(domain.InboundStatusCompleted), status)
	s.Equal(string(domain.QCInsufficientDamaged), qc)
}

func (s *InboundOrderSuite) TestCompleteInboundOrder_RejectsFromNonAccepted() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	_, err = s.cmd.CompleteInboundOrder(s.Ctx, created.ID, testOrgID, created.Version, domain.QCFullReceived)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeValidationError))
}

func (s *InboundOrderSuite) TestRetryUpdate_RejectsStaleVersion() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	staleVersion := created.Version - 1
	if staleVersion < 0 {
		staleVersion = 999
	}
	_, err = s.cmd.AcceptInboundOrder(s.Ctx, created.ID, testOrgID, staleVersion)
	s.Require().Error(err)
	s.True(errs.IsCode(err, errs.CodeConflictError))
}

func (s *InboundOrderSuite) TestGetInboundOrder_ReturnsHeaderOnly() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	got, err := s.qry.GetInboundOrder(s.Ctx, created.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(created.ID, got.ID)
}

func (s *InboundOrderSuite) TestGetInboundOrder_NotFound() {
	got, err := s.qry.GetInboundOrder(s.Ctx, "missing-id", testOrgID)
	s.Require().Error(err)
	s.Nil(got)
}

func (s *InboundOrderSuite) TestGetInboundOrderDetail_ReturnsItems() {
	created, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
	s.Require().NoError(err)

	got, err := s.qry.GetInboundOrderDetail(s.Ctx, created.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(created.ID, got.Header.ID)
	s.Require().Len(got.Items, 2)
	s.Equal("SKU-1", got.Items[0].Code)
}

func (s *InboundOrderSuite) TestListInboundOrders_ReturnsPaginated() {
	for i := 0; i < 3; i++ {
		_, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
		s.Require().NoError(err)
	}

	list, total, err := s.qry.ListInboundOrders(s.Ctx, domain.ListInboundOrdersInput{
		OrgID:  testOrgID,
		Limit:  10,
		Offset: 0,
	})
	s.Require().NoError(err)
	s.Equal(int32(3), total)
	s.Len(list, 3)
}

func (s *InboundOrderSuite) TestCountInboundOrders_MatchesListFilter() {
	for i := 0; i < 2; i++ {
		_, err := s.cmd.CreateInboundOrder(s.Ctx, s.createBasicInput())
		s.Require().NoError(err)
	}

	total, err := s.qry.CountInboundOrders(s.Ctx, domain.ListInboundOrdersInput{OrgID: testOrgID})
	s.Require().NoError(err)
	s.Equal(int32(2), total)
}

func (s *InboundOrderSuite) TestFilteringOptions_ReturnsStaticEnumLists() {
	wmsStatuses, sources := s.qry.FilteringOptions(s.Ctx)
	s.Contains(wmsStatuses, "NEW")
	s.Contains(wmsStatuses, "ACCEPTED")
	s.Contains(sources, "WMS")
	s.Contains(sources, "OMS")
}
