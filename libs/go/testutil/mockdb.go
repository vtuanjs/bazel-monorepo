package testutil

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

// MockDB is a fake database.Pool for usecase unit tests that need to exercise
// the transaction.WithTx branch where the context carries NO transaction, so
// WithTx must call Begin on the pool itself. Inject it as the command's db:
//
//	mockDB := testutil.NewMockDB()
//	sut := &command{db: mockDB, users: mockUsers}
//	// ctx has no tx → WithTx begins one on mockDB, runs fn, commits/rolls back
//	_, err := sut.RegisterUser(context.Background(), in)
//	assert.Equal(t, 1, mockDB.BeginCount)
//	assert.Equal(t, 1, mockDB.Tx.CommitCount) // 0 + RollbackCount==1 on error
//
// The repository calls inside the WithTx callback are mocked at the interface
// level, so the DB query methods (Exec/Query/QueryRow) are never reached and
// panic if called — a misuse signal. Begin returns Tx (or BeginErr when set).
type MockDB struct {
	Tx         *MockTx
	BeginErr   error
	BeginCount int
}

// NewMockDB returns a MockDB whose Begin yields a fresh MockTx.
func NewMockDB() *MockDB {
	return &MockDB{Tx: &MockTx{}}
}

// Begin records the call and returns Tx, or BeginErr if it is set.
func (m *MockDB) Begin(_ context.Context) (database.DBTX, error) {
	m.BeginCount++
	if m.BeginErr != nil {
		return nil, m.BeginErr
	}
	return m.Tx, nil
}

func (m *MockDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	panic("testutil.MockDB.Exec: repository calls must be mocked, not run against MockDB")
}

func (m *MockDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("testutil.MockDB.Query: repository calls must be mocked, not run against MockDB")
}

func (m *MockDB) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("testutil.MockDB.QueryRow: repository calls must be mocked, not run against MockDB")
}

// Close satisfies database.Pool; it is a no-op for the fake.
func (m *MockDB) Close() {}

// MockTx is a fake database.DBTX (pgx.Tx) returned by MockDB.Begin. It records
// Commit/Rollback so tests can assert which one transaction.WithTx invoked. The
// remaining pgx.Tx methods come from the nil embedded interface and must not be
// called (the querier is mocked, so the tx is never used for real queries).
type MockTx struct {
	database.DBTX
	CommitErr     error
	RollbackErr   error
	CommitCount   int
	RollbackCount int
}

// Commit records the call and returns CommitErr.
func (m *MockTx) Commit(context.Context) error {
	m.CommitCount++
	return m.CommitErr
}

// Rollback records the call and returns RollbackErr.
func (m *MockTx) Rollback(context.Context) error {
	m.RollbackCount++
	return m.RollbackErr
}
