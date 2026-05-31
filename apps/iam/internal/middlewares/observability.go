package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

const headerRequestID = "X-Request-Id"

// RequestID propagates an existing X-Request-Id header or generates a new UUID,
// writes it back to the response, and stores it in the request context.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(headerRequestID)
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set(headerRequestID, id)
		ctx := cserver.SetRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// SecureLogger logs each request's method, path, status, duration, and request ID.
// Authorization headers are never logged.
func SecureLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("%s %s %s",
			cserver.RequestIDFromCtx(r.Context()),
			r.Method,
			r.URL.Path,
		)

		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)

		log.Printf("%s %s %s %d %s",
			cserver.RequestIDFromCtx(r.Context()),
			r.Method,
			r.URL.Path,
			rw.status,
			time.Since(start),
		)
	})
}
