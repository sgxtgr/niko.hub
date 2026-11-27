package auth

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"strings"
)

type Claims struct {
	Role string `json:"role"`
	Type string `json:"typ"`
	jwt.RegisteredClaims
}

func Parse(header, secret, issuer string) (Claims, error) {
	var c Claims
	scheme, raw, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return c, errors.New("bearer required")
	}
	t, e := jwt.ParseWithClaims(strings.TrimSpace(raw), &c, func(t *jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if e != nil || !t.Valid || c.Type != "access" || uuid.Validate(c.Subject) != nil || uuid.Validate(c.ID) != nil {
		return Claims{}, errors.New("invalid access token")
	}
	return c, nil
}
