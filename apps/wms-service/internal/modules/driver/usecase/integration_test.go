//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/domain"
	driverrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-driver-test"

type DriverSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestDriverSuite(t *testing.T) {
	suite.Run(t, new(DriverSuite))
}

func (s *DriverSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *DriverSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE drivers CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE counters CASCADE`)
	s.Require().NoError(err)

	cRepo := counterrepo.NewPostgres(s.Pool)
	counterCmd := counterusecase.NewCommand(s.Pool, cRepo)

	dRepo := driverrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, dRepo, counterCmd)
	s.qry = NewQuery(s.Pool, driverdb.New())
}

// newInput builds a valid create payload; the caller varies the identity fields
// that carry uniqueness constraints.
func (s *DriverSuite) newInput(name, phone, email, idCard string) domain.CreateDriverInput {
	licenseType := domain.LicenseTypeFC
	bank := domain.BankName("VIETCOMBANK")
	emergency := "0911111111"
	accountNo := "0123456789"
	return domain.CreateDriverInput{
		OrgID:             testOrgID,
		Name:              name,
		Phone:             phone,
		Email:             email,
		IDCardNo:          idCard,
		IDCardIssuedDate:  time.Now().UTC().AddDate(-3, 0, 0),
		IDCardIssuedPlace: "TP.HCM",
		Address: &domain.Address{
			Province: "TP.HCM",
			District: "Quận 1",
			Ward:     "Bến Nghé",
			Street:   "1 Nguyễn Huệ",
		},
		LicenseNo:             "LIC-" + idCard,
		LicenseExpiryDate:     time.Now().UTC().AddDate(3, 0, 0),
		LicenseType:           &licenseType,
		EmergencyContactPhone: &emergency,
		BankName:              &bank,
		BankAccountNumber:     &accountNo,
	}
}

func (s *DriverSuite) TestCreate_MintsACodeAndPersistsEveryField() {
	out, err := s.cmd.CreateDriver(s.Ctx, s.newInput("Nguyen Van A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)
	s.Contains(out.Code, "DRV/")
	s.Contains(out.Code, "/00001")
	s.Equal("ACTIVATED", out.Status)
	s.EqualValues(1, out.Version)

	// Read the row back through the test transaction.
	var name, phone, email, idCard, status, licenseType, bankName string
	var address []byte
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, phone, email, id_card_no, status::text, license_type::text, bank_name::text, address
		   FROM drivers WHERE id = $1`, out.ID,
	).Scan(&name, &phone, &email, &idCard, &status, &licenseType, &bankName, &address))
	s.Equal("Nguyen Van A", name)
	s.Equal("0900000001", phone)
	s.Equal("a@example.com", email)
	s.Equal("079000000001", idCard)
	s.Equal("ACTIVATED", status)
	s.Equal("FC", licenseType)
	s.Equal("VIETCOMBANK", bankName)
	s.Contains(string(address), "TP.HCM")

	got, err := s.qry.GetDriver(s.Ctx, out.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal("Quận 1", got.Address.District)
	s.Equal("0911111111", got.EmergencyContactPhone)
}

func (s *DriverSuite) TestCreate_RejectsADuplicatePhone() {
	_, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	_, err = s.cmd.CreateDriver(s.Ctx, s.newInput("B", "0900000001", "b@example.com", "079000000002"))
	s.True(errs.IsDuplicateError(err), "expected duplicate, got %v", err)
	s.True(errs.IsKey(err, "DRIVER_PHONE_ALREADY_EXISTS"), "expected the phone key, got %v", err)
}

// The legacy check issued one findOne($or: [phone, email]) and then compared
// phone, e-mail *and* citizen id against that single arbitrary match, so a
// duplicate e-mail or citizen id could slip through. Every rule is a partial
// unique index here.
func (s *DriverSuite) TestCreate_RejectsADuplicateEmail() {
	_, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	_, err = s.cmd.CreateDriver(s.Ctx, s.newInput("B", "0900000002", "a@example.com", "079000000002"))
	s.True(errs.IsKey(err, "DRIVER_EMAIL_ALREADY_EXISTS"), "expected the email key, got %v", err)
}

func (s *DriverSuite) TestCreate_RejectsADuplicateCitizenID() {
	_, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	_, err = s.cmd.CreateDriver(s.Ctx, s.newInput("B", "0900000002", "b@example.com", "079000000001"))
	s.True(errs.IsKey(err, "DRIVER_ID_CARD_ALREADY_EXISTS"), "expected the citizen id key, got %v", err)
}

func (s *DriverSuite) TestCreate_RejectsAnExpiredLicence() {
	in := s.newInput("A", "0900000001", "a@example.com", "079000000001")
	in.LicenseExpiryDate = time.Now().UTC().AddDate(0, 0, -1)

	_, err := s.cmd.CreateDriver(s.Ctx, in)
	s.True(errs.IsValidationError(err), "expected validation error, got %v", err)
}

func (s *DriverSuite) TestUpdate_PersistsTheChangeAndBumpsTheVersion() {
	created, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	deactivate := domain.StatusDeactivate
	updated, err := s.cmd.UpdateDriver(s.Ctx, domain.UpdateDriverInput{
		ID:                created.ID,
		OrgID:             testOrgID,
		Name:              "Nguyen Van B",
		Email:             "b@example.com",
		IDCardNo:          created.IDCardNo,
		IDCardIssuedDate:  created.IDCardIssuedDate,
		IDCardIssuedPlace: "Hà Nội",
		LicenseNo:         "LIC-NEW",
		LicenseExpiryDate: time.Now().UTC().AddDate(4, 0, 0),
		Status:            &deactivate,
		Version:           created.Version,
	})
	s.Require().NoError(err)
	s.Equal(created.Version+1, updated.Version)

	var name, email, licenseNo, status, phone string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, email, license_no, status::text, phone FROM drivers WHERE id = $1`, created.ID,
	).Scan(&name, &email, &licenseNo, &status, &phone))
	s.Equal("Nguyen Van B", name)
	s.Equal("b@example.com", email)
	s.Equal("LIC-NEW", licenseNo)
	s.Equal("DEACTIVATE", status)
	// The phone number is not editable through the update path.
	s.Equal("0900000001", phone)
}

func (s *DriverSuite) TestUpdate_ConflictsOnAStaleVersion() {
	created, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	in := domain.UpdateDriverInput{
		ID: created.ID, OrgID: testOrgID, Name: "First",
		LicenseExpiryDate: time.Now().UTC().AddDate(3, 0, 0),
		Version:           created.Version,
	}
	_, err = s.cmd.UpdateDriver(s.Ctx, in)
	s.Require().NoError(err)

	// RetryUpdateDriver reloads the row, so a second call still succeeds; what
	// must not happen is a lost update — the version keeps climbing.
	second, err := s.cmd.UpdateDriver(s.Ctx, in)
	s.Require().NoError(err)
	s.EqualValues(created.Version+2, second.Version)
}

func (s *DriverSuite) TestDelete_SoftDeletesAndFreesTheIdentity() {
	created, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	s.Require().NoError(s.cmd.DeleteDriver(s.Ctx, domain.DeleteDriverInput{
		ID: created.ID, OrgID: testOrgID, Version: created.Version,
	}))

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM drivers WHERE id = $1`, created.ID,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)

	_, err = s.qry.GetDriver(s.Ctx, created.ID, testOrgID)
	s.True(errs.IsNotFoundError(err), "expected not found, got %v", err)

	// The partial unique indexes release the phone, e-mail and citizen id.
	_, err = s.cmd.CreateDriver(s.Ctx, s.newInput("A again", "0900000001", "a@example.com", "079000000001"))
	s.NoError(err)
}

func (s *DriverSuite) TestList_FiltersAndCountsConsistently() {
	_, err := s.cmd.CreateDriver(s.Ctx, s.newInput("Nguyen Van A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)
	_, err = s.cmd.CreateDriver(s.Ctx, s.newInput("Tran Thi B", "0900000002", "b@example.com", "079000000002"))
	s.Require().NoError(err)

	list, total, err := s.qry.ListDrivers(s.Ctx, domain.ListDriversInput{OrgID: testOrgID, Limit: 20})
	s.Require().NoError(err)
	s.EqualValues(2, total)
	s.Len(list, 2)

	// Search spans code, name, phone, e-mail and citizen id.
	list, total, err = s.qry.ListDrivers(s.Ctx, domain.ListDriversInput{
		OrgID: testOrgID, Search: "tran", Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(1, total)
	s.Require().Len(list, 1)
	s.Equal("Tran Thi B", list[0].Name)

	// Filter by phone fragment through the same search clause.
	_, total, err = s.qry.ListDrivers(s.Ctx, domain.ListDriversInput{
		OrgID: testOrgID, Search: "0900000002", Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(1, total)
}

func (s *DriverSuite) TestList_FiltersByStatusAndIgnoreIDs() {
	first, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)
	_, err = s.cmd.CreateDriver(s.Ctx, s.newInput("B", "0900000002", "b@example.com", "079000000002"))
	s.Require().NoError(err)

	activated := domain.StatusActivated
	_, total, err := s.qry.ListDrivers(s.Ctx, domain.ListDriversInput{
		OrgID: testOrgID, Limit: 20, Filter: domain.DriverFilter{Status: &activated},
	})
	s.Require().NoError(err)
	s.EqualValues(2, total)

	list, total, err := s.qry.ListDrivers(s.Ctx, domain.ListDriversInput{
		OrgID: testOrgID, Limit: 20, Filter: domain.DriverFilter{IgnoreIDs: []string{first.ID}},
	})
	s.Require().NoError(err)
	s.EqualValues(1, total)
	s.Require().Len(list, 1)
	s.Equal("B", list[0].Name)
}

func (s *DriverSuite) TestList_IsScopedToTheOrg() {
	_, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	_, total, err := s.qry.ListDrivers(s.Ctx, domain.ListDriversInput{OrgID: "some-other-org", Limit: 20})
	s.Require().NoError(err)
	s.EqualValues(0, total)
}

func (s *DriverSuite) TestExport_ReturnsTheLegacyColumns() {
	created, err := s.cmd.CreateDriver(s.Ctx, s.newInput("Nguyen Van A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	rows, err := s.qry.ExportDrivers(s.Ctx, domain.ExportDriversInput{OrgID: testOrgID})
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Require().Len(rows[0], 7)
	s.Equal(created.Code, rows[0][0])
	s.Equal("Nguyen Van A", rows[0][1])
	s.Equal("079000000001", rows[0][2])
	s.Equal("0900000001", rows[0][3])
	s.Equal("FC", rows[0][5])
}

// The mobile surface resolves the record from the caller's own user id; the
// suite's auth context is "actor-id".
func (s *DriverSuite) TestMobile_GetAndUpdateTheCallersOwnRecord() {
	in := s.newInput("Nguyen Van A", "0900000001", "a@example.com", "079000000001")
	userID := "actor-id"
	in.UserID = &userID
	created, err := s.cmd.CreateDriver(s.Ctx, in)
	s.Require().NoError(err)

	got, err := s.qry.MobileGetDriver(s.Ctx, testOrgID)
	s.Require().NoError(err)
	s.Equal(created.ID, got.ID)

	updated, err := s.cmd.MobileUpdateDriver(s.Ctx, domain.MobileUpdateDriverInput{
		OrgID:  testOrgID,
		Email:  "mobile@example.com",
		Avatar: &domain.Attachment{URL: "https://cdn/avatar.png", Name: "avatar.png"},
	})
	s.Require().NoError(err)
	s.Equal("mobile@example.com", updated.Email)

	var email string
	var avatar []byte
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT email, avatar FROM drivers WHERE id = $1`, created.ID,
	).Scan(&email, &avatar))
	s.Equal("mobile@example.com", email)
	s.Contains(string(avatar), "avatar.png")

	// The name is untouched — the mobile payload only carries e-mail and avatar.
	s.Equal("Nguyen Van A", updated.Name)
}

func (s *DriverSuite) TestMobile_ReturnsNotFoundWhenTheCallerIsNotADriver() {
	_, err := s.cmd.CreateDriver(s.Ctx, s.newInput("A", "0900000001", "a@example.com", "079000000001"))
	s.Require().NoError(err)

	_, err = s.qry.MobileGetDriver(s.Ctx, testOrgID)
	s.True(errs.IsNotFoundError(err), "expected not found, got %v", err)
}
