//go:build integration

package testutil

import (
	"context"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

// DBSuite handles the pool lifecycle and per-test transaction rollback.
// Embed in module suites. In any overriding SetupTest, call s.DBSuite.SetupTest()
// first to initialize Tx and Ctx before wiring dependencies.
//
// Set EnvFiles in an overriding SetupSuite (then call s.DBSuite.SetupSuite())
// to load service-specific .env files before connecting. The connection URL is
// read from DATABASE_URL; env files only seed it when it is not already set
// (godotenv.Load never overrides existing variables).
type DBSuite struct {
	suite.Suite
	// EnvFiles are optional .env files loaded in order before connecting.
	// Later files override earlier ones; all are optional (missing files are ignored).
	EnvFiles []string
	Pool     database.Pool
	Tx       database.DBTX
	Ctx      context.Context
	cancel   context.CancelFunc
}

func (s *DBSuite) SetupSuite() {
	for _, f := range s.EnvFiles {
		_ = godotenv.Load(f)
	}
	pool, err := database.Connect(context.Background(), &database.Config{URL: os.Getenv("DATABASE_URL")})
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
