package usecase

import (
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

var testJWTCfg = sharedjwt.Config{
	Secret:     []byte("test-secret"),
	AccessTTL:  15 * time.Minute,
	RefreshTTL: 7 * 24 * time.Hour,
}

// makeTokenWithKind creates a signed JWT with a specific "kind" claim.
// sharedjwt.GenerateRefreshToken produces kind="refresh" (lowercase), but
// GenerateToken validates against tokendomain.KindRefresh="REFRESH" (uppercase).
// This helper creates tokens that match what the check actually expects.
func makeTokenWithKind(secret []byte, userID, jti, kind string) string {
	type c struct {
		Kind string `json:"kind"`
		gojwt.RegisteredClaims
	}
	cl := c{
		Kind: kind,
		RegisteredClaims: gojwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID,
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, _ := gojwt.NewWithClaims(gojwt.SigningMethodHS256, cl).SignedString(secret)
	return tok
}
