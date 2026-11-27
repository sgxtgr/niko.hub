package auth

import (
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	secret := "test-secret-not-for-production"
	c := Claims{Role: "student", Type: "access", RegisteredClaims: jwt.RegisteredClaims{Issuer: "niko-core", Subject: "11111111-1111-4111-8111-111111111111", ID: "22222222-2222-4222-8222-222222222222", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	for _, typ := range []string{"access", "refresh"} {
		c.Type = typ
		s, e := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(secret))
		if e != nil {
			t.Fatal(e)
		}
		_, e = Parse("Bearer "+s, secret, "niko-core")
		if (e == nil) != (typ == "access") {
			t.Fatal("unexpected token result")
		}
	}
}
