package kafka

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"

	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// Header keys carried on every Kafka message. Exported so producers that write
// to a transactional outbox (and the Debezium column→header mapping) can stay
// in sync with ContextToHeaders/HeadersToContext.
const (
	HeaderUserID      = "x-user-id"
	HeaderJTI         = "x-jti"
	HeaderRequestID   = "x-request-id"
	HeaderOrgID       = "x-org-id"
	HeaderRole        = "x-role"
	HeaderOrgCode     = "x-org-code"
	HeaderOrgRoles    = "x-org-roles"
	HeaderTraceParent = "traceparent"
	HeaderTraceState  = "tracestate"
)

// ContextToHeaders extracts cserver values and the active OTel trace context
// from ctx into a flat map ready to be merged into a Message's Headers field.
// Empty values are omitted.
func ContextToHeaders(ctx context.Context) map[string]string {
	h := make(map[string]string)
	if v := cserver.UserIDFromCtx(ctx); v != "" {
		h[HeaderUserID] = v
	}
	if v := cserver.JTIFromCtx(ctx); v != "" {
		h[HeaderJTI] = v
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
	if v := cserver.OrgRolesFromCtx(ctx); len(v) > 0 {
		h[HeaderOrgRoles] = strings.Join(v, ",")
	}
	// Inject W3C Trace Context (traceparent / tracestate) so consumers can
	// continue the same distributed trace.
	otel.GetTextMapPropagator().Inject(ctx, propagation.MapCarrier(h))
	return h
}

// HeadersToContext restores cserver context values and the OTel trace context
// from a Message's Headers into a new context derived from ctx. Only the keys
// written by ContextToHeaders are read; all other headers are ignored.
func HeadersToContext(ctx context.Context, headers map[string]string) context.Context {
	if len(headers) == 0 {
		return ctx
	}
	// Restore OTel trace context first so any spans started inside the handler
	// are automatically children of the publishing span.
	ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier(headers))

	if v := headers[HeaderRequestID]; v != "" {
		ctx = cserver.SetRequestID(ctx, v)
	}

	userID := headers[HeaderUserID]
	jti := headers[HeaderJTI]
	role := headers[HeaderRole]
	if userID != "" || jti != "" || role != "" {
		ctx = cserver.SetAuthClaims(ctx, userID, jti, role)
	}

	orgID := headers[HeaderOrgID]
	orgCode := headers[HeaderOrgCode]
	var orgRoles []string
	if v := headers[HeaderOrgRoles]; v != "" {
		orgRoles = strings.Split(v, ",")
	}
	if orgID != "" || orgCode != "" || len(orgRoles) > 0 {
		ctx = cserver.SetOrgContext(ctx, orgID, orgCode, orgRoles)
	}

	return ctx
}
