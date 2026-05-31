package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestConstructors(t *testing.T) {
	t.Parallel()

	root := errors.New("root cause")

	tests := []struct {
		name      string
		err       error
		wantCode  errs.Code
		wantKey   string
		wantMsg   string
		wantRoot  error
		isChecker func(error) bool
	}{
		{
			name:      "NewValidationError",
			err:       errs.NewValidationError("field", "must be set", root),
			wantCode:  errs.CodeValidationError,
			wantKey:   "field",
			wantMsg:   "must be set",
			wantRoot:  root,
			isChecker: errs.IsValidationError,
		},
		{
			name:      "NewNotFoundError",
			err:       errs.NewNotFoundError("user", "not found", root),
			wantCode:  errs.CodeNotFoundError,
			wantKey:   "user",
			wantMsg:   "not found",
			wantRoot:  root,
			isChecker: errs.IsNotFoundError,
		},
		{
			name:      "NewUnauthorizedError",
			err:       errs.NewUnauthorizedError("token", "invalid", root),
			wantCode:  errs.CodeUnauthorizedError,
			wantKey:   "token",
			wantMsg:   "invalid",
			wantRoot:  root,
			isChecker: errs.IsUnauthorizedError,
		},
		{
			name:      "NewForbiddenError",
			err:       errs.NewForbiddenError("resource", "access denied", root),
			wantCode:  errs.CodeForbiddenError,
			wantKey:   "resource",
			wantMsg:   "access denied",
			wantRoot:  root,
			isChecker: errs.IsForbiddenError,
		},
		{
			name:      "NewDuplicateError",
			err:       errs.NewDuplicateError("email", "already exists", root),
			wantCode:  errs.CodeDuplicateError,
			wantKey:   "email",
			wantMsg:   "already exists",
			wantRoot:  root,
			isChecker: errs.IsDuplicateError,
		},
		{
			name:      "NewConflictError",
			err:       errs.NewConflictError("version", "stale", root),
			wantCode:  errs.CodeConflictError,
			wantKey:   "version",
			wantMsg:   "stale",
			wantRoot:  root,
			isChecker: errs.IsConflictError,
		},
		{
			name:      "NewTimeoutError",
			err:       errs.NewTimeoutError("db", "timed out", root),
			wantCode:  errs.CodeTimeoutError,
			wantKey:   "db",
			wantMsg:   "timed out",
			wantRoot:  root,
			isChecker: errs.IsTimeoutError,
		},
		{
			name:      "NewInternalError",
			err:       errs.NewInternalError("service", "unexpected", root),
			wantCode:  errs.CodeInternalError,
			wantKey:   "service",
			wantMsg:   "unexpected",
			wantRoot:  root,
			isChecker: errs.IsInternalError,
		},
		{
			name:      "NewTransactionError",
			err:       errs.NewTransactionError("tx", "rollback", root),
			wantCode:  errs.CodeTransactionError,
			wantKey:   "tx",
			wantMsg:   "rollback",
			wantRoot:  root,
			isChecker: errs.IsTransactionError,
		},
		{
			name:      "NewCancelledError",
			err:       errs.NewCancelledError("op", "cancelled", root),
			wantCode:  errs.CodeCancelledError,
			wantKey:   "op",
			wantMsg:   "cancelled",
			wantRoot:  root,
			isChecker: errs.IsCancelledError,
		},
		{
			name:      "NewAbortedError",
			err:       errs.NewAbortedError("op", "aborted", root),
			wantCode:  errs.CodeAbortedError,
			wantKey:   "op",
			wantMsg:   "aborted",
			wantRoot:  root,
			isChecker: errs.IsAbortedError,
		},
		{
			name:      "NewRetryableError",
			err:       errs.NewRetryableError("downstream", "unavailable", root),
			wantCode:  errs.CodeRetryableError,
			wantKey:   "downstream",
			wantMsg:   "unavailable",
			wantRoot:  root,
			isChecker: errs.IsRetryableError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appErr, ok := errs.Check(tt.err)
			if !ok {
				t.Fatalf("Check returned false for %s", tt.name)
			}
			if appErr.GetCode() != tt.wantCode {
				t.Errorf("GetCode() = %d, want %d", appErr.GetCode(), tt.wantCode)
			}
			if appErr.GetKey() != tt.wantKey {
				t.Errorf("GetKey() = %q, want %q", appErr.GetKey(), tt.wantKey)
			}
			if appErr.GetMessage() != tt.wantMsg {
				t.Errorf("GetMessage() = %q, want %q", appErr.GetMessage(), tt.wantMsg)
			}
			if appErr.GetRoot() != tt.wantRoot {
				t.Errorf("GetRoot() = %v, want %v", appErr.GetRoot(), tt.wantRoot)
			}
			if !tt.isChecker(tt.err) {
				t.Errorf("IsXxxError returned false for %s", tt.name)
			}
			if !errs.IsCode(tt.err, tt.wantCode) {
				t.Errorf("IsCode returned false for code %d", tt.wantCode)
			}
			if !errs.IsKey(tt.err, tt.wantKey) {
				t.Errorf("IsKey returned false for key %q", tt.wantKey)
			}
		})
	}
}

func TestNewError_CustomCode(t *testing.T) {
	t.Parallel()

	err := errs.NewError(errs.CodeUnknownError, "k", "msg", nil)
	appErr, ok := errs.Check(err)
	if !ok {
		t.Fatal("Check returned false")
	}
	if appErr.GetCode() != errs.CodeUnknownError {
		t.Errorf("expected CodeUnknownError, got %d", appErr.GetCode())
	}
	if appErr.GetRoot() != nil {
		t.Errorf("expected nil root, got %v", appErr.GetRoot())
	}
}

func TestError_ErrorString(t *testing.T) {
	t.Parallel()

	root := errors.New("root")
	err := errs.NewValidationError("mykey", "mymessage", root)
	appErr, _ := errs.Check(err)

	got := appErr.Error()
	want := fmt.Sprintf("key: %s, message: %s, root: %v", "mykey", "mymessage", root)
	if got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestGetCodeMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code errs.Code
		want string
	}{
		{errs.CodeUnknownError, "Unknown error"},
		{errs.CodeValidationError, "Validation error"},
		{errs.CodeNotFoundError, "Not found error"},
		{errs.CodeUnauthorizedError, "Unauthorized error"},
		{errs.CodeForbiddenError, "Forbidden error"},
		{errs.CodeDuplicateError, "Duplicate error"},
		{errs.CodeConflictError, "Conflict error"},
		{errs.CodeTimeoutError, "Timeout error"},
		{errs.CodeInternalError, "Internal error"},
		{errs.CodeTransactionError, "Transaction error"},
		{errs.CodeCancelledError, "Cancelled error"},
		{errs.CodeAbortedError, "Aborted error"},
		{errs.CodeRetryableError, "Retryable error"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			appErr := &errs.Error{Code: tt.code}
			if got := appErr.GetCodeMessage(); got != tt.want {
				t.Fatalf("GetCodeMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	t.Run("returns true for errs.Error", func(t *testing.T) {
		err := errs.NewValidationError("k", "m", nil)
		appErr, ok := errs.Check(err)
		if !ok {
			t.Fatal("expected ok=true")
		}
		if appErr == nil {
			t.Fatal("expected non-nil appErr")
		}
	})

	t.Run("returns false for plain error", func(t *testing.T) {
		_, ok := errs.Check(errors.New("plain"))
		if ok {
			t.Fatal("expected ok=false for plain error")
		}
	})

	t.Run("returns false for nil", func(t *testing.T) {
		_, ok := errs.Check(nil)
		if ok {
			t.Fatal("expected ok=false for nil")
		}
	})

	t.Run("works through wrapped error", func(t *testing.T) {
		inner := errs.NewNotFoundError("k", "m", nil)
		wrapped := fmt.Errorf("wrapped: %w", inner)
		_, ok := errs.Check(wrapped)
		if !ok {
			t.Fatal("expected Check to find wrapped errs.Error")
		}
	})
}

func TestIsKey(t *testing.T) {
	t.Parallel()

	t.Run("returns true for matching key", func(t *testing.T) {
		err := errs.NewValidationError("mykey", "msg", nil)
		if !errs.IsKey(err, "mykey") {
			t.Fatal("expected IsKey=true")
		}
	})

	t.Run("returns false for non-matching key", func(t *testing.T) {
		err := errs.NewValidationError("mykey", "msg", nil)
		if errs.IsKey(err, "otherkey") {
			t.Fatal("expected IsKey=false for wrong key")
		}
	})

	t.Run("returns false for non-errs error", func(t *testing.T) {
		if errs.IsKey(errors.New("plain"), "k") {
			t.Fatal("expected IsKey=false for plain error")
		}
	})
}

func TestIsXxxError_ReturnsFalseForWrongCode(t *testing.T) {
	t.Parallel()

	notFoundErr := errs.NewNotFoundError("k", "m", nil)
	if errs.IsValidationError(notFoundErr) {
		t.Error("IsValidationError should return false for NotFoundError")
	}
	if errs.IsInternalError(notFoundErr) {
		t.Error("IsInternalError should return false for NotFoundError")
	}
}
