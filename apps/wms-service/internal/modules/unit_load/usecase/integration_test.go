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
	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/domain"
	ulrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type UnitLoadSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestUnitLoadSuite(t *testing.T) {
	suite.Run(t, new(UnitLoadSuite))
}

func (s *UnitLoadSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *UnitLoadSuite) SetupTest() {
	s.DBSuite.SetupTest()

	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE unit_loads CASCADE`)
	s.Require().NoError(err)

	counterCmd := counterusecase.NewCommand(s.Pool, counterrepo.NewPostgres(s.Pool))
	repo := ulrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo, counterCmd)
	s.qry = NewQuery(s.Pool)
}

func (s *UnitLoadSuite) TestCreateUnitLoads_Success() {
	out, err := s.cmd.CreateUnitLoads(s.Ctx, domain.CreateUnitLoadsInput{
		OrgID:    "org-integ-1",
		Quantity: 3,
	})

	s.Require().NoError(err)
	s.Len(out, 3)
	for _, ul := range out {
		s.NotEmpty(ul.ID)
		s.Equal("org-integ-1", ul.OrgID)
		s.Equal(domain.StatusDraft, ul.Status)
	}

	// Verify rows persisted via Tx
	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM unit_loads WHERE org_id = $1 AND deleted_at IS NULL`, "org-integ-1",
	).Scan(&count))
	s.Equal(3, count)
}

func (s *UnitLoadSuite) TestListUnitLoads_Success() {
	_, err := s.cmd.CreateUnitLoads(s.Ctx, domain.CreateUnitLoadsInput{
		OrgID:    "org-integ-list",
		Quantity: 3,
	})
	s.Require().NoError(err)

	uls, total, err := s.qry.List(s.Ctx, domain.ListUnitLoadsInput{
		OrgID: "org-integ-list",
		Page:  1,
		Limit: 10,
	})

	s.Require().NoError(err)
	s.Len(uls, 3)
	s.Equal(int32(3), total)
}

func (s *UnitLoadSuite) TestGetUnitLoad_Success() {
	created, err := s.cmd.CreateUnitLoads(s.Ctx, domain.CreateUnitLoadsInput{
		OrgID:    "org-integ-get",
		Quantity: 1,
	})
	s.Require().NoError(err)

	got, err := s.qry.GetByID(s.Ctx, created[0].ID)

	s.Require().NoError(err)
	s.Equal(created[0].ID, got.ID)
	s.Equal("org-integ-get", got.OrgID)
}

func (s *UnitLoadSuite) TestGetUnitLoad_NotFound() {
	_, err := s.qry.GetByID(s.Ctx, "nonexistent-id")

	s.True(errs.IsNotFoundError(err))
}

func (s *UnitLoadSuite) TestUpdateUnitLoad_Success() {
	created, err := s.cmd.CreateUnitLoads(s.Ctx, domain.CreateUnitLoadsInput{
		OrgID:    "org-integ-update",
		Quantity: 1,
	})
	s.Require().NoError(err)
	ul := created[0]

	items := []byte(`{"sku": "SKU-001", "qty": 5}`)
	out, err := s.cmd.UpdateUnitLoad(s.Ctx, domain.UpdateUnitLoadInput{
		ID:      ul.ID,
		Status:  domain.StatusActive,
		Items:   items,
		Version: ul.Version,
	})

	s.Require().NoError(err)
	s.Equal(domain.StatusActive, out.Status)
	// items is stored as jsonb, which normalizes key order — compare JSON, not bytes.
	s.JSONEq(string(items), string(out.Items))

	// Verify persisted
	var status string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT status FROM unit_loads WHERE id = $1`, ul.ID,
	).Scan(&status))
	s.Equal("ACTIVE", status)
}

// A stale client version is a business conflict, rejected without retrying
// and without touching the row.
func (s *UnitLoadSuite) TestUpdateUnitLoad_StaleVersion() {
	created, err := s.cmd.CreateUnitLoads(s.Ctx, domain.CreateUnitLoadsInput{
		OrgID:    "org-integ-stale",
		Quantity: 1,
	})
	s.Require().NoError(err)
	ul := created[0]

	_, err = s.cmd.UpdateUnitLoad(s.Ctx, domain.UpdateUnitLoadInput{
		ID:      ul.ID,
		Status:  domain.StatusActive,
		Version: ul.Version + 1,
	})

	s.True(errs.IsKey(err, "UNIT_LOAD_VERSION_MISMATCH"))
	var status string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT status FROM unit_loads WHERE id = $1`, ul.ID,
	).Scan(&status))
	s.Equal("DRAFT", status)
}

func (s *UnitLoadSuite) TestDeleteUnitLoad_Success() {
	created, err := s.cmd.CreateUnitLoads(s.Ctx, domain.CreateUnitLoadsInput{
		OrgID:    "org-integ-delete",
		Quantity: 1,
	})
	s.Require().NoError(err)
	ul := created[0]

	err = s.cmd.DeleteUnitLoad(s.Ctx, domain.DeleteUnitLoadInput{
		ID:      ul.ID,
		Version: ul.Version,
	})
	s.Require().NoError(err)

	// Soft delete: row exists but deleted_at is set
	_, err = s.qry.GetByID(s.Ctx, ul.ID)
	s.True(errs.IsNotFoundError(err))

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM unit_loads WHERE id = $1`, ul.ID,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)
}
