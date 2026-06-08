package cserver

import "context"

type ctxKey int

const (
	ctxUserID ctxKey = iota
	ctxJTI
	ctxRoles
	ctxRequestID
	ctxOrgID
	ctxRole
	ctxOrgCode
	ctxOrgRole
)

// SetAuthClaims stores JWT auth claims in the context.
func SetAuthClaims(ctx context.Context, userID, jti string, roles []string, role string) context.Context {
	ctx = context.WithValue(ctx, ctxUserID, userID)
	ctx = context.WithValue(ctx, ctxJTI, jti)
	ctx = context.WithValue(ctx, ctxRoles, roles)
	ctx = context.WithValue(ctx, ctxRole, role)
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

// RoleFromCtx retrieves the role from the context.
func RoleFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxRole).(string)
	return v
}

// SetOrgContext stores organization ID, code, and role in the context.
func SetOrgContext(ctx context.Context, orgID, orgCode, orgRole string) context.Context {
	ctx = context.WithValue(ctx, ctxOrgID, orgID)
	ctx = context.WithValue(ctx, ctxOrgCode, orgCode)
	ctx = context.WithValue(ctx, ctxOrgRole, orgRole)
	return ctx
}

// OrgCodeFromCtx retrieves the organization code from the context.
func OrgCodeFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxOrgCode).(string)
	return v
}

// OrgRoleFromCtx retrieves the org-scoped role from the context.
func OrgRoleFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxOrgRole).(string)
	return v
}
