package middleware

import (
	"log"
	"net/http"

	csever "github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

// ErrorHandler recovers from panics and writes a 500 Internal Server Error response.
func ErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic recovered: req_id=%s %v", csever.RequestIDFromCtx(r.Context()), v)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
