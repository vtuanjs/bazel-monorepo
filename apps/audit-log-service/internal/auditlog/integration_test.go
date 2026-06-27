//go:build integration

package auditlog

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	"github.com/vtuanjsorg/monorepo/libs/go/topic"
	auditv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/audit/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// testTopic must match the topic the consumer subscribes to (topic.Audit), so
// the published record actually reaches it.
const testTopic = topic.Audit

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
	payload, err := proto.Marshal(&auditv1.AuditLog{
		Id:          id,
		TraceId:     "trace-smoke",
		Url:         "/audit.v1.AuditLogService/CreateAuditLogs",
		Header:      `{"x-source":"smoke"}`,
		Request:     `{"a":1}`,
		Response:    `{"ok":true}`,
		Status:      "OK",
		RequestedAt: timestamppb.New(now),
		RespondedAt: timestamppb.New(now),
		Duration:    7,
		OrgId:       "org-smoke",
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
