package middleware

import (
	"net/http"

	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

const headerRequestID = "X-Request-Id"

// RequestID propagates an existing X-Request-Id header or generates a new UUID,
// writes it back to the response, and stores it in the request context.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(headerRequestID)
		if id == "" {
			id = idutil.Uuidv7()
		}
		w.Header().Set(headerRequestID, id)
		ctx := cserver.SetRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
