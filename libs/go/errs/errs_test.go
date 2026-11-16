package errs

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructors(t *testing.T) {
	t.Parallel()

	root := errors.New("root cause")

	tests := []struct {
		name      string
		err       error
		wantCode  Code
		wantKey   string
		wantMsg   string
		wantRoot  error
		isChecker func(error) bool
	}{
		{
			name:      "NewValidationError",
			err:       NewValidationError("field", "must be set", root),
			wantCode:  CodeValidationError,
			wantKey:   "field",
			wantMsg:   "must be set",
			wantRoot:  root,
			isChecker: IsValidationError,
		},
		{
			name:      "NewNotFoundError",
			err:       NewNotFoundError("user", "not found", root),
			wantCode:  CodeNotFoundError,
			wantKey:   "user",
			wantMsg:   "not found",
			wantRoot:  root,
			isChecker: IsNotFoundError,
		},
		{
			name:      "NewUnauthorizedError",
			err:       NewUnauthorizedError("token", "invalid", root),
			wantCode:  CodeUnauthorizedError,
			wantKey:   "token",
			wantMsg:   "invalid",
			wantRoot:  root,
			isChecker: IsUnauthorizedError,
		},
		{
			name:      "NewForbiddenError",
			err:       NewForbiddenError("resource", "access denied", root),
			wantCode:  CodeForbiddenError,
			wantKey:   "resource",
			wantMsg:   "access denied",
			wantRoot:  root,
			isChecker: IsForbiddenError,
		},
		{
			name:      "NewDuplicateError",
			err:       NewDuplicateError("email", "already exists", root),
			wantCode:  CodeDuplicateError,
			wantKey:   "email",
			wantMsg:   "already exists",
			wantRoot:  root,
			isChecker: IsDuplicateError,
		},
		{
			name:      "NewConflictError",
			err:       NewConflictError("version", "stale", root),
			wantCode:  CodeConflictError,
			wantKey:   "version",
			wantMsg:   "stale",
			wantRoot:  root,
			isChecker: IsConflictError,
		},
		{
			name:      "NewTimeoutError",
			err:       NewTimeoutError("db", "timed out", root),
			wantCode:  CodeTimeoutError,
			wantKey:   "db",
			wantMsg:   "timed out",
			wantRoot:  root,
			isChecker: IsTimeoutError,
		},
		{
			name:      "NewInternalError",
			err:       NewInternalError("service", "unexpected", root),
			wantCode:  CodeInternalError,
			wantKey:   "service",
			wantMsg:   "unexpected",
			wantRoot:  root,
			isChecker: IsInternalError,
		},
		{
			name:      "NewTransactionError",
			err:       NewTransactionError("tx", "rollback", root),
			wantCode:  CodeTransactionError,
			wantKey:   "tx",
			wantMsg:   "rollback",
			wantRoot:  root,
			isChecker: IsTransactionError,
		},
		{
			name:      "NewCancelledError",
			err:       NewCancelledError("op", "cancelled", root),
			wantCode:  CodeCancelledError,
			wantKey:   "op",
			wantMsg:   "cancelled",
			wantRoot:  root,
			isChecker: IsCancelledError,
		},
		{
			name:      "NewAbortedError",
			err:       NewAbortedError("op", "aborted", root),
			wantCode:  CodeAbortedError,
			wantKey:   "op",
			wantMsg:   "aborted",
			wantRoot:  root,
			isChecker: IsAbortedError,
		},
		{
			name:      "NewRetryableError",
			err:       NewRetryableError("downstream", "unavailable", root),
			wantCode:  CodeRetryableError,
			wantKey:   "downstream",
			wantMsg:   "unavailable",
			wantRoot:  root,
			isChecker: IsRetryableError,
		},
		{
			name:      "NewConcurrentUpdateError",
			err:       NewConcurrentUpdateError("USER_UPDATE_CONFLICT", "stale version", root),
			wantCode:  CodeConcurrentUpdateError,
			wantKey:   "USER_UPDATE_CONFLICT",
			wantMsg:   "stale version",
			wantRoot:  root,
			isChecker: IsConcurrentUpdateError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appErr, ok := Check(tt.err)
			assert.True(t, ok)
			assert.Equal(t, tt.wantCode, appErr.GetCode())
			assert.Equal(t, tt.wantKey, appErr.GetKey())
			assert.Equal(t, tt.wantMsg, appErr.GetMessage())
			assert.Equal(t, tt.wantRoot, appErr.GetRoot())
			assert.True(t, tt.isChecker(tt.err))
			assert.True(t, IsCode(tt.err, tt.wantCode))
			assert.True(t, IsKey(tt.err, tt.wantKey))
		})
	}
}

func TestNewError_CustomCode(t *testing.T) {
	t.Parallel()

	err := NewError(CodeUnknownError, "k", "msg", nil)
	appErr, ok := Check(err)
	assert.True(t, ok)
	assert.Equal(t, CodeUnknownError, appErr.GetCode())
	assert.Nil(t, appErr.GetRoot())
}

func TestError_ErrorString(t *testing.T) {
	t.Parallel()

	root := errors.New("root")
	err := NewValidationError("mykey", "mymessage", root)
	appErr, _ := Check(err)

	want := fmt.Sprintf("key: %s, message: %s, root: %v", "mykey", "mymessage", root)
	assert.Equal(t, want, appErr.Error())
}

func TestGetCodeMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code Code
		want string
	}{
		{CodeUnknownError, "Unknown error"},
		{CodeValidationError, "Validation error"},
		{CodeNotFoundError, "Not found error"},
		{CodeUnauthorizedError, "Unauthorized error"},
		{CodeForbiddenError, "Forbidden error"},
		{CodeDuplicateError, "Duplicate error"},
		{CodeConflictError, "Conflict error"},
		{CodeTimeoutError, "Timeout error"},
		{CodeInternalError, "Internal error"},
		{CodeTransactionError, "Transaction error"},
		{CodeCancelledError, "Cancelled error"},
		{CodeAbortedError, "Aborted error"},
		{CodeRetryableError, "Retryable error"},
		{CodeConcurrentUpdateError, "Concurrent update error"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			appErr := &Error{Code: tt.code}
			assert.Equal(t, tt.want, appErr.GetCodeMessage())
		})
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	t.Run("returns true for Error", func(t *testing.T) {
		err := NewValidationError("k", "m", nil)
		appErr, ok := Check(err)
		assert.True(t, ok)
		assert.NotNil(t, appErr)
	})

	t.Run("returns false for plain error", func(t *testing.T) {
		_, ok := Check(errors.New("plain"))
		assert.False(t, ok)
	})

	t.Run("returns false for nil", func(t *testing.T) {
		_, ok := Check(nil)
		assert.False(t, ok)
	})

	t.Run("works through wrapped error", func(t *testing.T) {
		inner := NewNotFoundError("k", "m", nil)
		wrapped := fmt.Errorf("wrapped: %w", inner)
		_, ok := Check(wrapped)
		assert.True(t, ok)
	})
}

func TestIsKey(t *testing.T) {
	t.Parallel()

	t.Run("returns true for matching key", func(t *testing.T) {
		err := NewValidationError("mykey", "msg", nil)
		assert.True(t, IsKey(err, "mykey"))
	})

	t.Run("returns false for non-matching key", func(t *testing.T) {
		err := NewValidationError("mykey", "msg", nil)
		assert.False(t, IsKey(err, "otherkey"))
	})

	t.Run("returns false for non-errs error", func(t *testing.T) {
		assert.False(t, IsKey(errors.New("plain"), "k"))
	})
}

func TestIsXxxError_ReturnsFalseForWrongCode(t *testing.T) {
	t.Parallel()

	notFoundErr := NewNotFoundError("k", "m", nil)
	assert.False(t, IsValidationError(notFoundErr))
	assert.False(t, IsInternalError(notFoundErr))
}
