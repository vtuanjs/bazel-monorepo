package kafka

import (
	"context"
	"strings"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// Header keys carried on every Kafka message. Exported so producers that write
// to a transactional outbox (and the Debezium column→header mapping) can stay
// in sync with ContextToHeaders/HeadersToContext.
const (
	HeaderUserID    = "x-user-id"
	HeaderJTI       = "x-jti"
	HeaderRoles     = "x-roles"
	HeaderRequestID = "x-request-id"
	HeaderOrgID     = "x-org-id"
	HeaderRole      = "x-role"
	HeaderOrgCode   = "x-org-code"
	HeaderOrgRole   = "x-org-role"
)

// ContextToHeaders extracts cserver values from ctx into a flat map ready
// to be merged into a Message's Headers field. Empty values are omitted.
func ContextToHeaders(ctx context.Context) map[string]string {
	h := make(map[string]string)
	if v := cserver.UserIDFromCtx(ctx); v != "" {
		h[HeaderUserID] = v
	}
	if v := cserver.JTIFromCtx(ctx); v != "" {
		h[HeaderJTI] = v
	}
	if v := cserver.RolesFromCtx(ctx); len(v) > 0 {
		h[HeaderRoles] = strings.Join(v, ",")
	}
	if v := cserver.RequestIDFromCtx(ctx); v != "" {
		h[HeaderRequestID] = v
	}
	if v := cserver.OrgIDFromCtx(ctx); v != "" {
		h[HeaderOrgID] = v
	}
	if v := cserver.RoleFromCtx(ctx); v != "" {
		h[HeaderRole] = v
	}
	if v := cserver.OrgCodeFromCtx(ctx); v != "" {
		h[HeaderOrgCode] = v
	}
	if v := cserver.OrgRoleFromCtx(ctx); v != "" {
		h[HeaderOrgRole] = v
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
	if v := headers[HeaderRequestID]; v != "" {
		ctx = cserver.SetRequestID(ctx, v)
	}

	userID := headers[HeaderUserID]
	jti := headers[HeaderJTI]
	role := headers[HeaderRole]
	var roles []string
	if v := headers[HeaderRoles]; v != "" {
		roles = strings.Split(v, ",")
	}
	if userID != "" || jti != "" || len(roles) > 0 || role != "" {
		ctx = cserver.SetAuthClaims(ctx, userID, jti, roles, role)
	}

	orgID := headers[HeaderOrgID]
	orgCode := headers[HeaderOrgCode]
	orgRole := headers[HeaderOrgRole]
	if orgID != "" || orgCode != "" || orgRole != "" {
		ctx = cserver.SetOrgContext(ctx, orgID, orgCode, orgRole)
	}

	return ctx
}
