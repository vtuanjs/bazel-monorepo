package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

func TestLocale(t *testing.T) {
	t.Parallel()

	t.Run("fall back to defaults when headers are absent", func(t *testing.T) {
		var locale, tz string
		handler := Locale(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			locale = cserver.LocaleFromCtx(r.Context())
			tz = cserver.TimezoneFromCtx(r.Context())
		}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		assert.Equal(t, defaultLocale, locale)
		assert.Equal(t, defaultTimezone, tz)
		assert.Equal(t, defaultLocale, rec.Header().Get(headerLocale))
		assert.Equal(t, defaultTimezone, rec.Header().Get(headerTimezone))
	})

	t.Run("propagate locale and positive timezone from headers", func(t *testing.T) {
		var locale, tz string
		handler := Locale(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			locale = cserver.LocaleFromCtx(r.Context())
			tz = cserver.TimezoneFromCtx(r.Context())
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(headerLocale, "vi")
		req.Header.Set(headerTimezone, "9")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, "vi", locale)
		assert.Equal(t, "9", tz)
		assert.Equal(t, "vi", rec.Header().Get(headerLocale))
		assert.Equal(t, "9", rec.Header().Get(headerTimezone))
	})

	t.Run("propagate negative timezone offset", func(t *testing.T) {
		var tz string
		handler := Locale(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tz = cserver.TimezoneFromCtx(r.Context())
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(headerTimezone, "-4")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, "-4", tz)
		assert.Equal(t, "-4", rec.Header().Get(headerTimezone))
	})

	t.Run("propagate fractional timezone offset", func(t *testing.T) {
		var tz string
		handler := Locale(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tz = cserver.TimezoneFromCtx(r.Context())
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(headerTimezone, "4.5")
		handler.ServeHTTP(rec, req)
		assert.Equal(t, "4.5", tz)
		assert.Equal(t, "4.5", rec.Header().Get(headerTimezone))
	})
}
