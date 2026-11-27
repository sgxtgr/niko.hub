package auth

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"niko-hub/core-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

type Claims struct {
	Role      domain.Role `json:"role"`
	TokenType TokenType   `json:"typ"`
	SessionID string      `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
}

type TokenPair struct {
	AccessToken      string
	AccessTTL        time.Duration
	RefreshToken     string
	RefreshSessionID uuid.UUID
	RefreshExpiresAt time.Time
}

func NewTokenManager(secret, issuer string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		secret: []byte(secret), issuer: issuer, accessTTL: accessTTL, refreshTTL: refreshTTL, now: time.Now,
	}
}

func (m *TokenManager) IssuePair(user domain.User) (TokenPair, error) {
	now := m.now().UTC()
	sessionID := uuid.New()
	access, err := m.sign(user, uuid.New(), sessionID, AccessToken, now, now.Add(m.accessTTL))
	if err != nil {
		return TokenPair{}, err
	}
	refreshExpiry := now.Add(m.refreshTTL)
	refresh, err := m.sign(user, sessionID, sessionID, RefreshToken, now, refreshExpiry)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken: access, AccessTTL: m.accessTTL, RefreshToken: refresh,
		RefreshSessionID: sessionID, RefreshExpiresAt: refreshExpiry,
	}, nil
}

func (m *TokenManager) Parse(raw string, expected TokenType) (Claims, error) {
	claims := Claims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid {
		return Claims{}, domain.ErrInvalidToken
	}
	if claims.TokenType != expected || claims.Subject == "" || claims.ID == "" {
		return Claims{}, domain.ErrInvalidToken
	}
	if _, err = uuid.Parse(claims.Subject); err != nil {
		return Claims{}, domain.ErrInvalidToken
	}
	if _, err = uuid.Parse(claims.ID); err != nil {
		return Claims{}, domain.ErrInvalidToken
	}
	return claims, nil
}

func (m *TokenManager) sign(user domain.User, id, sessionID uuid.UUID, tokenType TokenType, issuedAt, expiresAt time.Time) (string, error) {
	claims := Claims{
		Role: user.Role, TokenType: tokenType, SessionID: sessionID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: m.issuer, Subject: user.ID.String(), ID: id.String(),
			IssuedAt: jwt.NewNumericDate(issuedAt), ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign %s token: %w", tokenType, err)
	}
	return signed, nil
}

func TokenHash(raw string) []byte {
	hash := sha256.Sum256([]byte(raw))
	return hash[:]
}

func IDsFromClaims(claims Claims) (uuid.UUID, uuid.UUID, error) {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, uuid.Nil, errors.Join(domain.ErrInvalidToken, err)
	}
	sessionID, err := uuid.Parse(claims.ID)
	if err != nil {
		return uuid.Nil, uuid.Nil, errors.Join(domain.ErrInvalidToken, err)
	}
	return userID, sessionID, nil
}
