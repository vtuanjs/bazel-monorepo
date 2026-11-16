//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	attachrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository"
	attachusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/usecase"
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/domain"
	checkingrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository"
	checkdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type CheckingSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestCheckingSuite(t *testing.T) {
	suite.Run(t, new(CheckingSuite))
}

func (s *CheckingSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *CheckingSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE checkings, counters CASCADE`)
	s.Require().NoError(err)

	counterRepo := counterrepo.NewPostgres(s.Pool)
	counter := counterusecase.NewCommand(s.Pool, counterRepo)

	attachRepo := attachrepo.NewPostgres()
	attach := attachusecase.NewCommand(s.Pool, attachRepo)

	repo := checkingrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo, counter, attach)
	s.qry = NewQuery(s.Pool, checkdb.New())
}

func (s *CheckingSuite) TestCreateChecking_And_GetChecking() {
	const orgID = "org-1"

	out, err := s.cmd.CreateChecking(s.Ctx, domain.CreateCheckingInput{
		OrgID:        orgID,
		VehiclePlate: "51A-12345",
		DriverName:   "Nguyen Van A",
		DriverPhone:  "0901234567",
		DriverIDNo:   "123456789",
		Remark:       "test remark",
	})
	s.Require().NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(orgID, out.OrgID)
	s.Equal(domain.StatusDraft, out.Status)
	s.Equal("51A-12345", out.VehiclePlate)
	s.Equal("Nguyen Van A", out.DriverName)

	// Verify row persisted via s.Tx
	var code string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT code FROM checkings WHERE id = $1`, out.ID,
	).Scan(&code))
	s.Equal(out.Code, code)

	// GetChecking via query
	got, err := s.qry.GetChecking(s.Ctx, out.ID, orgID)
	s.Require().NoError(err)
	s.Equal(out.ID, got.ID)
	s.Equal("51A-12345", got.VehiclePlate)
}

func (s *CheckingSuite) TestUpdateChecking_Status() {
	const orgID = "org-1"

	created, err := s.cmd.CreateChecking(s.Ctx, domain.CreateCheckingInput{
		OrgID:        orgID,
		VehiclePlate: "51B-99999",
		DriverName:   "Driver B",
	})
	s.Require().NoError(err)

	updated, err := s.cmd.UpdateChecking(s.Ctx, domain.UpdateCheckingInput{
		ID:           created.ID,
		OrgID:        orgID,
		Status:       domain.StatusChecking,
		VehiclePlate: "51B-99999",
		DriverName:   "Driver B Updated",
		Version:      1,
	})
	s.Require().NoError(err)
	s.Equal(domain.StatusChecking, updated.Status)
	s.Equal("Driver B Updated", updated.DriverName)

	// Verify persisted status
	var status string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT status FROM checkings WHERE id = $1`, created.ID,
	).Scan(&status))
	s.Equal("CHECKING", status)
}

func (s *CheckingSuite) TestDeleteChecking() {
	const orgID = "org-1"

	created, err := s.cmd.CreateChecking(s.Ctx, domain.CreateCheckingInput{
		OrgID:      orgID,
		DriverName: "Driver To Delete",
	})
	s.Require().NoError(err)

	err = s.cmd.DeleteChecking(s.Ctx, domain.DeleteCheckingInput{
		ID:      created.ID,
		OrgID:   orgID,
		Version: 1,
	})
	s.Require().NoError(err)

	// Verify soft delete
	var deletedAt *string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at::text FROM checkings WHERE id = $1`, created.ID,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)
}

func (s *CheckingSuite) TestRegisterDriver() {
	const orgID = "org-register"

	out, err := s.cmd.RegisterDriver(s.Ctx, domain.RegisterDriverInput{
		OrgID:        orgID,
		VehiclePlate: "30A-11111",
		DriverName:   "Self Register Driver",
		DriverPhone:  "0909090909",
		DriverIDNo:   "987654321",
	})
	s.Require().NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(orgID, out.OrgID)
	s.Equal(domain.StatusDraft, out.Status)
	s.Equal("30A-11111", out.VehiclePlate)
	s.Equal("Self Register Driver", out.DriverName)

	// Verify persisted
	var plate string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT vehicle_plate FROM checkings WHERE id = $1`, out.ID,
	).Scan(&plate))
	s.Equal("30A-11111", plate)
}
