// Package api provides ConnectRPC response helpers and proto conversion utilities.
package api

import (
	"connectrpc.com/connect"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func codeMapping(code errs.Code) connect.Code {
	switch code {
	case errs.CodeValidationError:
		return connect.CodeInvalidArgument
	case errs.CodeNotFoundError:
		return connect.CodeNotFound
	case errs.CodeUnauthorizedError:
		return connect.CodeUnauthenticated
	case errs.CodeForbiddenError:
		return connect.CodePermissionDenied
	case errs.CodeDuplicateError:
		return connect.CodeAlreadyExists
	case errs.CodeConflictError:
		return connect.CodeFailedPrecondition
	case errs.CodeTimeoutError:
		return connect.CodeDeadlineExceeded
	case errs.CodeInternalError:
		return connect.CodeInternal
	case errs.CodeTransactionError:
		return connect.CodeInternal
	case errs.CodeCancelledError:
		return connect.CodeCanceled
	case errs.CodeRetryableError:
		return connect.CodeUnavailable
	case errs.CodeUnknownError:
		return connect.CodeUnknown
	case errs.CodeAbortedError:
		return connect.CodeAborted
	case errs.CodeUnimplementedError:
		return connect.CodeUnimplemented
	case errs.CodeConcurrentUpdateError:
		return connect.CodeAborted
	default:
		return connect.CodeUnknown
	}
}

// NewRPCError converts an error to a *connect.Error.
// If err is nil, returns nil.
// Typed errs.Error values are mapped to the appropriate connect.Code;
// unknown errors fall back to connect.CodeInternal.
func NewRPCError(err error) *connect.Error {
	if err == nil {
		return nil
	}

	if appErr, ok := errs.Check(err); ok {
		return connect.NewError(codeMapping(appErr.GetCode()), appErr)
	}

	appErr := &errs.Error{
		Code:    errs.CodeInternalError,
		Message: err.Error(),
		Root:    err,
	}
	return connect.NewError(connect.CodeInternal, appErr)
}

// ResOK wraps a proto message in a successful connect.Response.
func ResOK[T any](message *T) (*connect.Response[T], error) {
	return connect.NewResponse(message), nil
}
