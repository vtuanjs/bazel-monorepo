package middleware

import (
	"fmt"
	"net/http"

	csever "github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
)

// NewErrorHandler returns an http middleware that recovers from panics and
// writes a 500 Internal Server Error response.
func NewErrorHandler(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.Error(r.Context(), fmt.Sprintf("panic recovered [request_id=%s]", csever.RequestIDFromCtx(r.Context())), fmt.Errorf("%v", v))
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
