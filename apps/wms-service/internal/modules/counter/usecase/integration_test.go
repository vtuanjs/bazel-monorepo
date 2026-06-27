//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type CounterSuite struct {
	testutil.DBSuite
	cmd *Command
}

func TestCounterSuite(t *testing.T) {
	suite.Run(t, new(CounterSuite))
}

func (s *CounterSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *CounterSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE counters CASCADE`)
	s.Require().NoError(err)
	repo := counterrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
}

func (s *CounterSuite) TestNextCode_MonotonicSequence() {
	code1, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)

	code2, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)

	code3, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)

	// Codes must be monotonically increasing
	s.Contains(code1, "/00001")
	s.Contains(code2, "/00002")
	s.Contains(code3, "/00003")

	// All codes share the same name prefix and date
	s.Contains(code1, "PO/")
	s.Contains(code2, "PO/")
	s.Contains(code3, "PO/")
}

func (s *CounterSuite) TestNextCode_IsolatedByName() {
	poCode, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)

	soCode, err := s.cmd.NextCode(s.Ctx, "org-1", "SO")
	s.Require().NoError(err)

	// Different names start their own sequence at 00001
	s.Contains(poCode, "/00001")
	s.Contains(soCode, "/00001")
	s.Contains(poCode, "PO/")
	s.Contains(soCode, "SO/")
}

func (s *CounterSuite) TestNextCode_IsolatedByOrg() {
	codeOrg1, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)

	codeOrg2, err := s.cmd.NextCode(s.Ctx, "org-2", "PO")
	s.Require().NoError(err)

	// Different orgs start their own sequence at 00001
	s.Contains(codeOrg1, "/00001")
	s.Contains(codeOrg2, "/00001")
}

func (s *CounterSuite) TestNextCode_DateReset() {
	// Mint two codes for today
	_, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)
	_, err = s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)

	// Simulate a date rollover by setting last_date to yesterday
	_, err = s.Tx.Exec(s.Ctx,
		`UPDATE counters SET last_date = CURRENT_DATE - 1 WHERE org_id = $1 AND name = $2`,
		"org-1", "PO",
	)
	s.Require().NoError(err)

	// After the date change, the next call should reset the sequence to 00001
	code, err := s.cmd.NextCode(s.Ctx, "org-1", "PO")
	s.Require().NoError(err)
	s.Contains(code, "/00001")
}
