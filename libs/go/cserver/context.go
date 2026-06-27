package cserver

import "context"

type ctxKey int

const (
	ctxUserID ctxKey = iota
	ctxJTI
	ctxRequestID
	ctxOrgID
	ctxRole
	ctxOrgCode
	ctxOrgRoles
	ctxLocale
	ctxTimezone
)

// SetAuthClaims stores JWT auth claims in the context.
func SetAuthClaims(ctx context.Context, userID, jti, role string) context.Context {
	ctx = context.WithValue(ctx, ctxUserID, userID)
	ctx = context.WithValue(ctx, ctxJTI, jti)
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

// SetOrgContext stores organization ID, code, and roles in the context.
func SetOrgContext(ctx context.Context, orgID, orgCode string, orgRoles []string) context.Context {
	ctx = context.WithValue(ctx, ctxOrgID, orgID)
	ctx = context.WithValue(ctx, ctxOrgCode, orgCode)
	ctx = context.WithValue(ctx, ctxOrgRoles, orgRoles)
	return ctx
}

// OrgCodeFromCtx retrieves the organization code from the context.
func OrgCodeFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxOrgCode).(string)
	return v
}

// OrgRolesFromCtx retrieves the org-scoped roles from the context.
func OrgRolesFromCtx(ctx context.Context) []string {
	v, _ := ctx.Value(ctxOrgRoles).([]string)
	return v
}

// SetLocale stores the request locale (e.g. "en", "vi") in the context.
func SetLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, ctxLocale, locale)
}

// LocaleFromCtx retrieves the request locale from the context.
func LocaleFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxLocale).(string)
	return v
}

// SetTimezone stores the request timezone offset in hours (e.g. "9", "-4",
// "4.5") in the context.
func SetTimezone(ctx context.Context, tz string) context.Context {
	return context.WithValue(ctx, ctxTimezone, tz)
}

// TimezoneFromCtx retrieves the request timezone offset in hours from the context.
func TimezoneFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxTimezone).(string)
	return v
}
