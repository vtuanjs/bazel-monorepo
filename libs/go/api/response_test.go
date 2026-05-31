package api_test

import (
	"errors"
	"testing"

	"connectrpc.com/connect"

	"github.com/vtuanjsorg/monorepo/libs/go/api"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestNewRPCError(t *testing.T) {
	t.Parallel()

	t.Run("returns nil for nil error", func(t *testing.T) {
		if got := api.NewRPCError(nil); got != nil {
			t.Fatalf("expected nil, got %v", got)
		}
	})

	t.Run("plain error maps to CodeInternal", func(t *testing.T) {
		rpcErr := api.NewRPCError(errors.New("something went wrong"))
		if rpcErr == nil {
			t.Fatal("expected non-nil rpcErr")
		}
		if rpcErr.Code() != connect.CodeInternal {
			t.Errorf("Code() = %v, want %v", rpcErr.Code(), connect.CodeInternal)
		}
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rpcErr := api.NewRPCError(tt.err)
			if rpcErr == nil {
				t.Fatalf("expected non-nil rpcErr for %s", tt.name)
			}
			if rpcErr.Code() != tt.wantCode {
				t.Errorf("Code() = %v, want %v", rpcErr.Code(), tt.wantCode)
			}
		})
	}
}

func TestResOK(t *testing.T) {
	t.Parallel()

	type Msg struct{ Value string }

	t.Run("returns non-nil response with nil error", func(t *testing.T) {
		msg := &Msg{Value: "hello"}
		resp, err := api.ResOK(msg)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if resp == nil {
			t.Fatal("expected non-nil response")
		}
	})

	t.Run("response contains the original message", func(t *testing.T) {
		msg := &Msg{Value: "world"}
		resp, _ := api.ResOK(msg)
		if resp.Msg != msg {
			t.Errorf("Msg = %v, want %v", resp.Msg, msg)
		}
	})
}
