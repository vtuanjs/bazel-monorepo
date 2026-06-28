//go:build integration

package auditlog

import (
	"context"
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	auditevent "github.com/vtuanjsorg/monorepo/libs/go/events/auditlog"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

// testTopic must match the topic the consumer subscribes to
// (auditevent.TopicAuditLog), so the published record actually reaches it.
const testTopic = auditevent.TopicAuditLog

type ConsumerSuite struct {
	testutil.DBSuite
	log logger.Logger
}

func TestConsumerSuite(t *testing.T) {
	suite.Run(t, new(ConsumerSuite))
}

func (s *ConsumerSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..") // apps/audit-log-service
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
	s.log = logger.New(logger.Options{PrintLevel: logger.LevelError, FileLevel: logger.LevelError})
}

// TestPublishLandsInDB is the end-to-end smoke test: a record published to the
// topic flows through the consumer and is persisted. The service writes via the
// suite's transaction, so the row is rolled back after the test.
func (s *ConsumerSuite) TestPublishLandsInDB() {
	svc := NewService(s.Tx, s.log)
	k := testutil.NewInMemoryKafka()
	consumer := NewConsumer(svc, k, "audit-smoke-group", s.log)

	ctx, cancel := context.WithCancel(s.Ctx)
	defer cancel()
	go func() { _ = consumer.Run(ctx) }()
	k.WaitForSubscribers(testTopic, 1) // avoid racing the subscribe goroutine

	id := idutil.Uuidv7()
	now := time.Now().UTC()
	payload, err := json.Marshal(auditevent.AuditLog{
		ID:          id,
		TraceID:     "trace-smoke",
		URL:         "/audit.v1.AuditLogService/CreateAuditLogs",
		Header:      json.RawMessage(`{"x-source":"smoke"}`),
		Request:     json.RawMessage(`{"a":1}`),
		Response:    json.RawMessage(`{"ok":true}`),
		Status:      "OK",
		RequestedAt: now,
		RespondedAt: now,
		Duration:    7,
		OrgID:       "org-smoke",
		Source:      "smoke-test",
	})
	s.Require().NoError(err)

	// InMemoryKafka delivers synchronously, so the row is written before Publish returns.
	s.Require().NoError(k.Publish(s.Ctx, kafka.PublishMessage{Topic: testTopic, Value: payload}))

	var (
		gotStatus string
		gotSource string
	)
	err = s.Tx.QueryRow(s.Ctx,
		`SELECT status, source FROM audit_logs WHERE id = $1`, id,
	).Scan(&gotStatus, &gotSource)
	s.Require().NoError(err, "published record should be persisted")
	s.Equal("OK", gotStatus)
	s.Equal("smoke-test", gotSource)
}
