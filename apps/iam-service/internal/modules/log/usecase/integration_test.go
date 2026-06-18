//go:build integration

package usecase

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/domain"
	logrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/log/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type LogSuite struct {
	testutil.DBSuite
	cmd *command
}

func TestLogSuite(t *testing.T) {
	suite.Run(t, new(LogSuite))
}

func (s *LogSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *LogSuite) SetupTest() {
	s.DBSuite.SetupTest()
	// Clear any rows committed to the pool by earlier runs so reads through the
	// per-test tx start from an empty table.
	_, err := s.Pool.Exec(s.Ctx, `TRUNCATE TABLE audit_logs`)
	s.Require().NoError(err)
	// Write through the per-test tx so inserts roll back in teardown.
	s.cmd = NewCommand(logrepo.NewPostgres(s.Tx))
}

func (s *LogSuite) newLog() domain.AuditLog {
	now := time.Now().UTC().Truncate(time.Microsecond)
	userID := idutil.Uuidv7()
	return domain.AuditLog{
		ID:          idutil.Uuidv7(),
		TraceID:     idutil.Uuidv7(),
		URL:         "/iam.v1.UserService/CreateUser",
		Header:      json.RawMessage(`{"Content-Type":"application/json"}`),
		Request:     json.RawMessage(`{"email":"test@example.com"}`),
		Response:    json.RawMessage(`{"id":"user-1"}`),
		Status:      "OK",
		RequestedAt: now,
		RespondedAt: now.Add(10 * time.Millisecond),
		Duration:    10,
		OrgID:       "org-1",
		UserID:      &userID,
		Source:      "iam",
	}
}

func (s *LogSuite) TestInsertAuditLog_PersistsBatch() {
	logs := []domain.AuditLog{s.newLog(), s.newLog()}

	err := s.cmd.InsertAuditLog(s.Ctx, logs)
	s.Require().NoError(err)

	// Verify both rows landed, reading back through the per-test tx.
	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM audit_logs WHERE source = 'iam'`,
	).Scan(&count))
	s.Equal(2, count)

	// Spot-check the persisted columns of the first record.
	var (
		traceID string
		url     string
		status  string
		orgID   string
		userID  *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT trace_id, url, status, org_id, user_id FROM audit_logs WHERE id = $1`, logs[0].ID,
	).Scan(&traceID, &url, &status, &orgID, &userID))
	s.Equal(logs[0].TraceID, traceID)
	s.Equal(logs[0].URL, url)
	s.Equal(logs[0].Status, status)
	s.Equal(logs[0].OrgID, orgID)
	s.Require().NotNil(userID)
	s.Equal(*logs[0].UserID, *userID)
}

func (s *LogSuite) TestInsertAuditLog_PersistsNullUserID() {
	l := s.newLog()
	l.UserID = nil

	err := s.cmd.InsertAuditLog(s.Ctx, []domain.AuditLog{l})
	s.Require().NoError(err)

	var userID *string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT user_id FROM audit_logs WHERE id = $1`, l.ID,
	).Scan(&userID))
	s.Nil(userID)
}

func (s *LogSuite) TestInsertAuditLog_EmptyBatchIsNoOp() {
	err := s.cmd.InsertAuditLog(s.Ctx, nil)
	s.Require().NoError(err)

	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM audit_logs`,
	).Scan(&count))
	s.Equal(0, count)
}
