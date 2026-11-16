//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	attachrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository"
	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/domain"
	partnerrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-partner-test"

type PartnerSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestPartnerSuite(t *testing.T) {
	suite.Run(t, new(PartnerSuite))
}

func (s *PartnerSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *PartnerSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE partners CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE attachments CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE counters CASCADE`)
	s.Require().NoError(err)

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	aRepo := attachrepo.NewPostgres()

	pRepo := partnerrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, pRepo, counterCmd, aRepo)
	s.qry = NewQuery(s.Pool, partnerdb.New(), aRepo)
}

func (s *PartnerSuite) TestCreate_ThenGet() {
	out, err := s.cmd.CreatePartner(s.Ctx, domain.CreatePartnerInput{
		OrgID:       testOrgID,
		Name:        "Acme Corp",
		PartnerType: domain.PartnerTypeCustomer,
		Phone:       strPtr("0900000001"),
		Email:       strPtr("acme@example.com"),
		TaxCode:     strPtr("TX001"),
		Attachments: []domain.AttachmentItemInput{{URL: "https://files/contract.pdf", Name: "contract.pdf"}},
	})
	s.Require().NoError(err)
	s.NotEmpty(out.ID)
	s.Equal("Acme Corp", out.Name)
	s.Equal(domain.PartnerTypeCustomer, out.PartnerType)
	s.Contains(out.Code, "PTN/")

	got, err := s.qry.GetPartner(s.Ctx, out.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(out.ID, got.ID)
	s.Equal("Acme Corp", got.Name)
	s.Require().Len(got.Attachments, 1)
	s.Equal("https://files/contract.pdf", got.Attachments[0].URL)
}

func (s *PartnerSuite) TestUpdate_ChangesFields() {
	created, err := s.cmd.CreatePartner(s.Ctx, domain.CreatePartnerInput{
		OrgID:       testOrgID,
		Name:        "Old Name",
		PartnerType: domain.PartnerTypeSupplier,
	})
	s.Require().NoError(err)

	updated, err := s.cmd.UpdatePartner(s.Ctx, domain.UpdatePartnerInput{
		ID:          created.ID,
		OrgID:       testOrgID,
		Name:        "New Name",
		PartnerType: domain.PartnerTypeBoth,
		Email:       strPtr("new@example.com"),
		Version:     1,
	})
	s.Require().NoError(err)
	s.Equal("New Name", updated.Name)
	s.Equal(domain.PartnerTypeBoth, updated.PartnerType)
	s.Equal("new@example.com", updated.Email)
}

func (s *PartnerSuite) TestDelete_SoftDeletes() {
	created, err := s.cmd.CreatePartner(s.Ctx, domain.CreatePartnerInput{
		OrgID:       testOrgID,
		Name:        "To Delete",
		PartnerType: domain.PartnerTypeBoth,
	})
	s.Require().NoError(err)

	err = s.cmd.DeletePartner(s.Ctx, domain.DeletePartnerInput{
		ID:      created.ID,
		OrgID:   testOrgID,
		Version: 1,
	})
	s.Require().NoError(err)

	// Deleted record should not be findable
	got, err := s.qry.GetPartner(s.Ctx, created.ID, testOrgID)
	s.Require().Error(err)
	s.Nil(got)
}

func (s *PartnerSuite) TestList_ReturnsPaginatedResults() {
	for _, name := range []string{"Partner A", "Partner B", "Partner C"} {
		_, err := s.cmd.CreatePartner(s.Ctx, domain.CreatePartnerInput{
			OrgID:       testOrgID,
			Name:        name,
			PartnerType: domain.PartnerTypeBoth,
		})
		s.Require().NoError(err)
	}

	list, total, err := s.qry.ListPartners(s.Ctx, domain.ListPartnersInput{
		OrgID:  testOrgID,
		Limit:  10,
		Offset: 0,
	})
	s.Require().NoError(err)
	s.Equal(int32(3), total)
	s.Len(list, 3)
}

func strPtr(s string) *string { return &s }
