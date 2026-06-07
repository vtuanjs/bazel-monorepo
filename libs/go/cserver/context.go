package cserver

import "context"

type ctxKey int

const (
	ctxUserID    ctxKey = iota
	ctxJTI
	ctxRoles
	ctxRequestID
	ctxOrgID
	ctxIsInternal
)

// SetAuthClaims stores JWT auth claims in the context.
func SetAuthClaims(ctx context.Context, userID, jti string, roles []string, isInternal bool) context.Context {
	ctx = context.WithValue(ctx, ctxUserID, userID)
	ctx = context.WithValue(ctx, ctxJTI, jti)
	ctx = context.WithValue(ctx, ctxRoles, roles)
	ctx = context.WithValue(ctx, ctxIsInternal, isInternal)
	return ctx
}

// UserIDFromCtx retrieves the authenticated user's ID from ctx.
func UserIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxUserID).(string)
	return v
}

// JTIFromCtx retrieves the JWT ID (jti) from ctx.
func JTIFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxJTI).(string)
	return v
}

// RolesFromCtx retrieves the user's roles from ctx.
func RolesFromCtx(ctx context.Context) []string {
	v, _ := ctx.Value(ctxRoles).([]string)
	return v
}

// RequestIDFromCtx retrieves the request ID from the context.
func RequestIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxRequestID).(string)
	return v
}

// SetRequestID set the request ID to the context
func SetRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxRequestID, id)
}

// SetOrgID stores the organization ID in the context.
func SetOrgID(ctx context.Context, orgID string) context.Context {
	return context.WithValue(ctx, ctxOrgID, orgID)
}

// OrgIDFromCtx retrieves the organization ID from the context.
func OrgIDFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxOrgID).(string)
	return v
}

// IsInternalFromCtx retrieves the is_internal flag from the context.
func IsInternalFromCtx(ctx context.Context) bool {
	v, _ := ctx.Value(ctxIsInternal).(bool)
	return v
}
