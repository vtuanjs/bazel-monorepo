//go:build integration

package testutil

import (
	"context"
	"path/filepath"
	"runtime"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/config"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// serviceRoot is the absolute path to apps/iam-service, resolved at init time
// from this file's location so tests launched from any directory find .env files.
var serviceRoot = func() string {
	_, file, _, _ := runtime.Caller(0)
	// file = .../apps/iam-service/internal/testutil/suite.go → go up 2 dirs to iam-service/
	return filepath.Join(filepath.Dir(file), "..", "..")
}()

func loadEnv() {
	// Load base env, then let .env.local override. Both files are optional.
	_ = godotenv.Load(filepath.Join(serviceRoot, ".env"))
	_ = godotenv.Load(filepath.Join(serviceRoot, ".env.local"))
}

// DBSuite handles the pool lifecycle and per-test transaction rollback.
// Embed in module suites. In any overriding SetupTest, call s.DBSuite.SetupTest()
// first to initialize Tx and Ctx before wiring dependencies.
type DBSuite struct {
	suite.Suite
	Pool   *database.DBPool
	Tx     database.DBTX
	Ctx    context.Context
	cancel context.CancelFunc
}

func (s *DBSuite) SetupSuite() {
	loadEnv()
	cfg, err := config.Load()
	s.Require().NoError(err)
	pool, err := database.Connect(context.Background(), &database.Config{URL: cfg.Database.URL})
	s.Require().NoError(err)
	s.Pool = pool
}

func (s *DBSuite) SetupTest() {
	s.Ctx, s.cancel = context.WithTimeout(context.Background(), 15*time.Second)
	s.Ctx = cserver.SetAuthClaims(s.Ctx, "actor-id", "jti", []string{"admin"}, "admin")

	tx, err := s.Pool.Begin(s.Ctx)
	s.Require().NoError(err)
	s.Tx = tx
	s.Ctx = transaction.SetTx(s.Ctx, tx)
}

func (s *DBSuite) TearDownTest() {
	_ = s.Tx.Rollback(context.Background())
	s.cancel()
}

func (s *DBSuite) TearDownSuite() {
	s.Pool.Close()
}
