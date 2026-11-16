package api

import (
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestNewRPCError(t *testing.T) {
	t.Parallel()

	t.Run("returns nil for nil error", func(t *testing.T) {
		assert.Nil(t, NewRPCError(nil))
	})

	t.Run("plain error maps to CodeInternal", func(t *testing.T) {
		rpcErr := NewRPCError(errors.New("something went wrong"))
		assert.NotNil(t, rpcErr)
		assert.Equal(t, connect.CodeInternal, rpcErr.Code())
	})

	tests := []struct {
		name     string
		err      error
		wantCode connect.Code
	}{
		{
			name:     "ValidationError maps to CodeInvalidArgument",
			err:      errs.NewValidationError("field", "required", nil),
			wantCode: connect.CodeInvalidArgument,
		},
		{
			name:     "NotFoundError maps to CodeNotFound",
			err:      errs.NewNotFoundError("user", "not found", nil),
			wantCode: connect.CodeNotFound,
		},
		{
			name:     "UnauthorizedError maps to CodeUnauthenticated",
			err:      errs.NewUnauthorizedError("token", "invalid", nil),
			wantCode: connect.CodeUnauthenticated,
		},
		{
			name:     "ForbiddenError maps to CodePermissionDenied",
			err:      errs.NewForbiddenError("resource", "forbidden", nil),
			wantCode: connect.CodePermissionDenied,
		},
		{
			name:     "DuplicateError maps to CodeAlreadyExists",
			err:      errs.NewDuplicateError("email", "taken", nil),
			wantCode: connect.CodeAlreadyExists,
		},
		{
			name:     "ConflictError maps to CodeFailedPrecondition",
			err:      errs.NewConflictError("version", "stale", nil),
			wantCode: connect.CodeFailedPrecondition,
		},
		{
			name:     "TimeoutError maps to CodeDeadlineExceeded",
			err:      errs.NewTimeoutError("db", "timeout", nil),
			wantCode: connect.CodeDeadlineExceeded,
		},
		{
			name:     "InternalError maps to CodeInternal",
			err:      errs.NewInternalError("svc", "internal", nil),
			wantCode: connect.CodeInternal,
		},
		{
			name:     "TransactionError maps to CodeInternal",
			err:      errs.NewTransactionError("tx", "rollback", nil),
			wantCode: connect.CodeInternal,
		},
		{
			name:     "CancelledError maps to CodeCanceled",
			err:      errs.NewCancelledError("op", "cancelled", nil),
			wantCode: connect.CodeCanceled,
		},
		{
			name:     "AbortedError maps to CodeAborted",
			err:      errs.NewAbortedError("op", "aborted", nil),
			wantCode: connect.CodeAborted,
		},
		{
			name:     "RetryableError maps to CodeUnavailable",
			err:      errs.NewRetryableError("svc", "unavailable", nil),
			wantCode: connect.CodeUnavailable,
		},
		{
			name:     "ConcurrentUpdateError maps to CodeAborted",
			err:      errs.NewConcurrentUpdateError("USER_UPDATE_CONFLICT", "stale version", nil),
			wantCode: connect.CodeAborted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rpcErr := NewRPCError(tt.err)
			assert.NotNil(t, rpcErr)
			assert.Equal(t, tt.wantCode, rpcErr.Code())
		})
	}
}

func TestResOK(t *testing.T) {
	t.Parallel()

	type Msg struct{ Value string }

	t.Run("returns non-nil response with nil error", func(t *testing.T) {
		msg := &Msg{Value: "hello"}
		resp, err := ResOK(msg)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("response contains the original message", func(t *testing.T) {
		msg := &Msg{Value: "world"}
		resp, _ := ResOK(msg)
		assert.Equal(t, msg, resp.Msg)
	})
}
