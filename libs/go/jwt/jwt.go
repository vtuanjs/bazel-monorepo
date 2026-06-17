package jwt

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

type Config struct {
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewConfig(secret, accessTTL, refreshTTL string) (Config, error) {
	a, err := parseDuration(accessTTL)
	if err != nil {
		return Config{}, fmt.Errorf("invalid access TTL: %w", err)
	}
	r, err := parseDuration(refreshTTL)
	if err != nil {
		return Config{}, fmt.Errorf("invalid refresh TTL: %w", err)
	}
	return Config{Secret: []byte(secret), AccessTTL: a, RefreshTTL: r}, nil
}

// parseDuration extends time.ParseDuration with a "d" (days) suffix, since TTL
// config values are expressed in days (e.g. "7d"). Any non-day duration falls
// through to time.ParseDuration unchanged.
func parseDuration(s string) (time.Duration, error) {
	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.ParseFloat(days, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid duration %q: %w", s, err)
		}
		return time.Duration(n * float64(24*time.Hour)), nil
	}
	return time.ParseDuration(s)
}

type GeneratedToken struct {
	Token     string
	JTI       string
	ExpiresAt time.Time
}

type ParsedToken struct {
	JTI      string
	Kind     string
	UserID   string
	Role     string
	OrgID    string
	OrgCode  string
	OrgRoles []string
}

type Claims struct {
	Kind     string   `json:"kind"`
	Role     string   `json:"role"`
	OrgID    string   `json:"org_id,omitempty"`
	OrgCode  string   `json:"org_code,omitempty"`
	OrgRoles []string `json:"org_roles,omitempty"`
	gojwt.RegisteredClaims
}

type AccessTokenInput struct {
	UserID   string
	Role     string
	OrgID    string
	OrgCode  string
	OrgRoles []string
}

func GenerateAccessToken(cfg Config, input AccessTokenInput) (*GeneratedToken, error) {
	return sign(cfg.Secret, cfg.AccessTTL, "ACCESS", input)
}

func GenerateRefreshToken(cfg Config, input AccessTokenInput) (*GeneratedToken, error) {
	return sign(cfg.Secret, cfg.RefreshTTL, "REFRESH", input)
}

func ParseJTI(secret []byte, tokenStr string) (*ParsedToken, error) {
	cl := &Claims{}
	tok, err := gojwt.ParseWithClaims(tokenStr, cl, func(t *gojwt.Token) (any, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil || !tok.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return &ParsedToken{
		JTI:      cl.ID,
		Kind:     cl.Kind,
		UserID:   cl.Subject,
		Role:     cl.Role,
		OrgID:    cl.OrgID,
		OrgCode:  cl.OrgCode,
		OrgRoles: cl.OrgRoles,
	}, nil
}

func sign(secret []byte, duration time.Duration, kind string, input AccessTokenInput) (*GeneratedToken, error) {
	jti := idutil.Uuidv7()
	exp := time.Now().UTC().Add(duration)
	cl := Claims{
		Kind:     kind,
		Role:     input.Role,
		OrgID:    input.OrgID,
		OrgCode:  input.OrgCode,
		OrgRoles: input.OrgRoles,
		RegisteredClaims: gojwt.RegisteredClaims{
			ID:        jti,
			Subject:   input.UserID,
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
