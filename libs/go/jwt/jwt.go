package jwt

import (
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Config struct {
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewConfig(secret, accessTTL, refreshTTL string) (Config, error) {
	a, err := time.ParseDuration(accessTTL)
	if err != nil {
		return Config{}, fmt.Errorf("invalid access TTL: %w", err)
	}
	r, err := time.ParseDuration(refreshTTL)
	if err != nil {
		return Config{}, fmt.Errorf("invalid refresh TTL: %w", err)
	}
	return Config{Secret: []byte(secret), AccessTTL: a, RefreshTTL: r}, nil
}

type GeneratedToken struct {
	Token     string
	JTI       string
	ExpiresAt time.Time
}

type ParsedToken struct {
	JTI        string
	Kind       string
	UserID     string
	IsInternal bool
}

type claims struct {
	Roles      []string `json:"roles"`
	Kind       string   `json:"kind"`
	IsInternal bool     `json:"is_internal"`
	gojwt.RegisteredClaims
}

func GenerateAccessToken(cfg Config, userID string, roles []string, isInternal bool) (*GeneratedToken, error) {
	return sign(cfg.Secret, cfg.AccessTTL, "access", userID, roles, isInternal)
}

func GenerateRefreshToken(cfg Config, userID string) (*GeneratedToken, error) {
	return sign(cfg.Secret, cfg.RefreshTTL, "refresh", userID, nil, false)
}

func ParseJTI(secret []byte, tokenStr string) (*ParsedToken, error) {
	cl := &claims{}
	tok, err := gojwt.ParseWithClaims(tokenStr, cl, func(t *gojwt.Token) (any, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil || !tok.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return &ParsedToken{JTI: cl.ID, Kind: cl.Kind, UserID: cl.Subject, IsInternal: cl.IsInternal}, nil
}

func sign(secret []byte, duration time.Duration, kind, userID string, roles []string, isInternal bool) (*GeneratedToken, error) {
	jti := uuid.Must(uuid.NewV7()).String()
	exp := time.Now().UTC().Add(duration)
	cl := claims{
		Roles:      roles,
		Kind:       kind,
		IsInternal: isInternal,
		RegisteredClaims: gojwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID,
			ExpiresAt: gojwt.NewNumericDate(exp),
			IssuedAt:  gojwt.NewNumericDate(time.Now().UTC()),
		},
	}
	tokenStr, err := gojwt.NewWithClaims(gojwt.SigningMethodHS256, cl).SignedString(secret)
	if err != nil {
		return nil, err
	}
	return &GeneratedToken{Token: tokenStr, JTI: jti, ExpiresAt: exp}, nil
}
