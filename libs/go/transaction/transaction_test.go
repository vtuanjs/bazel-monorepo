package transaction

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	mockdatabase "github.com/vtuanjsorg/monorepo/libs/go/database/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestTxFromCtx_NoTxInCtx(t *testing.T) {
	assert.Nil(t, TxFromCtx(context.Background()))
}

func TestWithTx(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		mockPool *mockdatabase.MockPool
		mockTx   *mockdatabase.MockDBTX
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		return &testSuite{mockPool: mockdatabase.NewMockPool(ctrl), mockTx: mockdatabase.NewMockDBTX(ctrl)}
	}

	t.Run("return nil and commit when fn succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Commit(gomock.Any()).Return(nil)
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error { return nil })
		// assert
		assert.NoError(t, err)
	})

	t.Run("return nil when concurrent update error resolves on retry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil).Times(2)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		s.mockTx.EXPECT().Commit(gomock.Any()).Return(nil)
		calls := 0
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error {
			calls++
			if calls == 1 {
				return errs.NewConcurrentUpdateError("X_UPDATE_CONFLICT", "stale version", nil)
			}
			return nil
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, 2, calls)
	})

	t.Run("return wrapped concurrent update error after max attempts", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil).Times(3)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).Times(3)
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error {
			return errs.NewConcurrentUpdateError("X_UPDATE_CONFLICT", "stale version", nil)
		})
		// assert
		assert.True(t, errs.IsKey(err, "X_UPDATE_CONFLICT"))
		assert.ErrorContains(t, err, "after 3 attempts")
	})

	t.Run("return conflict error without retry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — a business-rule conflict must not be retried
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		calls := 0
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error {
			calls++
			return errs.NewConflictError("X_ALREADY_ACTIVE", "already active", nil)
		})
		// assert
		assert.True(t, errs.IsKey(err, "X_ALREADY_ACTIVE"))
		assert.Equal(t, 1, calls)
	})

	t.Run("return nil when serialization failure resolves on retry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil).Times(2)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		s.mockTx.EXPECT().Commit(gomock.Any()).Return(nil)
		calls := 0
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error {
			calls++
			if calls == 1 {
				return &pgconn.PgError{Code: "40001"}
			}
			return nil
		})
		// assert
		assert.NoError(t, err)
		assert.Equal(t, 2, calls)
	})

	t.Run("return concurrent update error after max attempts when deadlock persists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil).Times(3)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil).Times(3)
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error { return &pgconn.PgError{Code: "40P01"} })
		// assert
		assert.True(t, errs.IsKey(err, "TX_DEADLOCK_DETECTED"))
	})

	t.Run("return retryable error without retry", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — generic Retryable (e.g. a third-party outage) must not re-run the tx
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		calls := 0
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error {
			calls++
			return errs.NewRetryableError("UPSTREAM_UNAVAILABLE", "upstream down", nil)
		})
		// assert
		assert.True(t, errs.IsRetryableError(err))
		assert.Equal(t, 1, calls)
	})

	t.Run("return error without retry when error is plain", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error { return errors.New("boom") })
		// assert
		assert.EqualError(t, err, "boom")
	})

	t.Run("return error when begin fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(nil, errors.New("pool exhausted"))
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error { return nil })
		// assert
		assert.ErrorContains(t, err, "pool exhausted")
	})

	t.Run("return error and roll back when commit fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange
		s.mockPool.EXPECT().Begin(ctx).Return(s.mockTx, nil)
		s.mockTx.EXPECT().Commit(gomock.Any()).Return(errors.New("commit failed"))
		s.mockTx.EXPECT().Rollback(gomock.Any()).Return(nil)
		// act
		err := WithTx(ctx, s.mockPool, func(context.Context) error { return nil })
		// assert
		assert.ErrorContains(t, err, "commit failed")
	})

	t.Run("run fn once without retry when ctx already carries a tx", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		// arrange — no Begin expected
		tctx := SetTx(ctx, database.DBTX(s.mockTx))
		calls := 0
		// act
		err := WithTx(tctx, s.mockPool, func(context.Context) error {
			calls++
			return errs.NewConcurrentUpdateError("X_UPDATE_CONFLICT", "stale version", nil)
		})
		// assert
		assert.True(t, errs.IsConcurrentUpdateError(err))
		assert.Equal(t, 1, calls)
	})
}
