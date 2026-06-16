package kafka

import (
	"context"
	"strings"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

const (
	headerUserID    = "x-user-id"
	headerJTI       = "x-jti"
	headerRoles     = "x-roles"
	headerRequestID = "x-request-id"
	headerOrgID     = "x-org-id"
	headerRole      = "x-role"
	headerOrgCode   = "x-org-code"
	headerOrgRole   = "x-org-role"
)

// ContextToHeaders extracts cserver values from ctx into a flat map ready
// to be merged into a Message's Headers field. Empty values are omitted.
func ContextToHeaders(ctx context.Context) map[string]string {
	h := make(map[string]string)
	if v := cserver.UserIDFromCtx(ctx); v != "" {
		h[headerUserID] = v
	}
	if v := cserver.JTIFromCtx(ctx); v != "" {
		h[headerJTI] = v
	}
	if v := cserver.RolesFromCtx(ctx); len(v) > 0 {
		h[headerRoles] = strings.Join(v, ",")
	}
	if v := cserver.RequestIDFromCtx(ctx); v != "" {
		h[headerRequestID] = v
	}
	if v := cserver.OrgIDFromCtx(ctx); v != "" {
		h[headerOrgID] = v
	}
	if v := cserver.RoleFromCtx(ctx); v != "" {
		h[headerRole] = v
	}
	if v := cserver.OrgCodeFromCtx(ctx); v != "" {
		h[headerOrgCode] = v
	}
	if v := cserver.OrgRoleFromCtx(ctx); v != "" {
		h[headerOrgRole] = v
	}
	return h
}

// HeadersToContext restores cserver context values from a Message's Headers
// into a new context derived from ctx. Only the keys written by
// ContextToHeaders are read; all other headers are ignored.
func HeadersToContext(ctx context.Context, headers map[string]string) context.Context {
	if len(headers) == 0 {
		return ctx
	}
	if v := headers[headerRequestID]; v != "" {
		ctx = cserver.SetRequestID(ctx, v)
	}

	userID := headers[headerUserID]
	jti := headers[headerJTI]
	role := headers[headerRole]
	var roles []string
	if v := headers[headerRoles]; v != "" {
		roles = strings.Split(v, ",")
	}
	if userID != "" || jti != "" || len(roles) > 0 || role != "" {
		ctx = cserver.SetAuthClaims(ctx, userID, jti, roles, role)
	}

	orgID := headers[headerOrgID]
	orgCode := headers[headerOrgCode]
	orgRole := headers[headerOrgRole]
	if orgID != "" || orgCode != "" || orgRole != "" {
		ctx = cserver.SetOrgContext(ctx, orgID, orgCode, orgRole)
	}

	return ctx
}
