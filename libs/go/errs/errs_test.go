package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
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
			assert.True(t, ok)
			assert.Equal(t, tt.wantCode, appErr.GetCode())
			assert.Equal(t, tt.wantKey, appErr.GetKey())
			assert.Equal(t, tt.wantMsg, appErr.GetMessage())
			assert.Equal(t, tt.wantRoot, appErr.GetRoot())
			assert.True(t, tt.isChecker(tt.err))
			assert.True(t, errs.IsCode(tt.err, tt.wantCode))
			assert.True(t, errs.IsKey(tt.err, tt.wantKey))
		})
	}
}

func TestNewError_CustomCode(t *testing.T) {
	t.Parallel()

	err := errs.NewError(errs.CodeUnknownError, "k", "msg", nil)
	appErr, ok := errs.Check(err)
	assert.True(t, ok)
	assert.Equal(t, errs.CodeUnknownError, appErr.GetCode())
	assert.Nil(t, appErr.GetRoot())
}

func TestError_ErrorString(t *testing.T) {
	t.Parallel()

	root := errors.New("root")
	err := errs.NewValidationError("mykey", "mymessage", root)
	appErr, _ := errs.Check(err)

	want := fmt.Sprintf("key: %s, message: %s, root: %v", "mykey", "mymessage", root)
	assert.Equal(t, want, appErr.Error())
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
			assert.Equal(t, tt.want, appErr.GetCodeMessage())
		})
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	t.Run("returns true for errs.Error", func(t *testing.T) {
		err := errs.NewValidationError("k", "m", nil)
		appErr, ok := errs.Check(err)
		assert.True(t, ok)
		assert.NotNil(t, appErr)
	})

	t.Run("returns false for plain error", func(t *testing.T) {
		_, ok := errs.Check(errors.New("plain"))
		assert.False(t, ok)
	})

	t.Run("returns false for nil", func(t *testing.T) {
		_, ok := errs.Check(nil)
		assert.False(t, ok)
	})

	t.Run("works through wrapped error", func(t *testing.T) {
		inner := errs.NewNotFoundError("k", "m", nil)
		wrapped := fmt.Errorf("wrapped: %w", inner)
		_, ok := errs.Check(wrapped)
		assert.True(t, ok)
	})
}

func TestIsKey(t *testing.T) {
	t.Parallel()

	t.Run("returns true for matching key", func(t *testing.T) {
		err := errs.NewValidationError("mykey", "msg", nil)
		assert.True(t, errs.IsKey(err, "mykey"))
	})

	t.Run("returns false for non-matching key", func(t *testing.T) {
		err := errs.NewValidationError("mykey", "msg", nil)
		assert.False(t, errs.IsKey(err, "otherkey"))
	})

	t.Run("returns false for non-errs error", func(t *testing.T) {
		assert.False(t, errs.IsKey(errors.New("plain"), "k"))
	})
}

func TestIsXxxError_ReturnsFalseForWrongCode(t *testing.T) {
	t.Parallel()

	notFoundErr := errs.NewNotFoundError("k", "m", nil)
	assert.False(t, errs.IsValidationError(notFoundErr))
	assert.False(t, errs.IsInternalError(notFoundErr))
}
