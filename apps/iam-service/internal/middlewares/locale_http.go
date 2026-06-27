package middleware

import (
	"net/http"

	cserver "github.com/vtuanjsorg/monorepo/libs/go/cserver"
)

const (
	headerLocale   = "X-Locale"
	headerTimezone = "X-Tz"

	defaultLocale   = "en"
	defaultTimezone = "0"
)

// Locale reads the X-Locale and X-Tz request headers, stores them in the
// request context, and echoes them back on the response. X-Locale is a
// language tag (e.g. "en", "vi"); X-Tz is a timezone offset in hours as a
// string (e.g. "9", "-4", "4.5"). Missing values fall back to the default
// locale and UTC ("0").
func Locale(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale := r.Header.Get(headerLocale)
		if locale == "" {
			locale = defaultLocale
		}

		tz := r.Header.Get(headerTimezone)
		if tz == "" {
			tz = defaultTimezone
		}

		w.Header().Set(headerLocale, locale)
		w.Header().Set(headerTimezone, tz)

		ctx := cserver.SetLocale(r.Context(), locale)
		ctx = cserver.SetTimezone(ctx, tz)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
