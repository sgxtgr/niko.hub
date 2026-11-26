package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"niko-hub/core-service/internal/domain"

	"github.com/google/uuid"
)

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash, displayName string, role domain.Role) (domain.User, error)
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	CreateRefreshSession(ctx context.Context, session domain.RefreshSession) error
	RotateRefreshSession(ctx context.Context, currentID uuid.UUID, currentHash []byte, next domain.RefreshSession) error
	RevokeRefreshSession(ctx context.Context, id uuid.UUID, tokenHash []byte) error
}

type Service struct {
	repository Repository
	tokens     *TokenManager
}

type AuthResult struct {
	User domain.User
	Pair TokenPair
}

func NewService(repository Repository, tokens *TokenManager) *Service {
	return &Service{repository: repository, tokens: tokens}
}

func (s *Service) Register(ctx context.Context, email, password, displayName string) (AuthResult, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return AuthResult{}, err
	}
	if err = validatePassword(password); err != nil {
		return AuthResult{}, err
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" || strings.ContainsRune(displayName, '\x00') {
		return AuthResult{}, fmt.Errorf("%w: displayName must contain a valid name", domain.ErrInvalidInput)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.repository.CreateUser(ctx, email, hash, displayName, domain.RoleStudent)
	if err != nil {
		return AuthResult{}, err
	}
	return s.createSession(ctx, user)
}

func (s *Service) Login(ctx context.Context, email, password string) (AuthResult, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return AuthResult{}, domain.ErrInvalidCredential
	}
	user, err := s.repository.UserByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return AuthResult{}, domain.ErrInvalidCredential
	}
	if err != nil {
		return AuthResult{}, err
	}
	if !VerifyPassword(user.PasswordHash, password) || !user.IsActive {
		return AuthResult{}, domain.ErrInvalidCredential
	}
	return s.createSession(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (AuthResult, error) {
	claims, err := s.tokens.Parse(rawRefreshToken, RefreshToken)
	if err != nil {
		return AuthResult{}, domain.ErrInvalidToken
	}
	userID, sessionID, err := IDsFromClaims(claims)
	if err != nil {
		return AuthResult{}, domain.ErrInvalidToken
	}
	user, err := s.repository.UserByID(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return AuthResult{}, domain.ErrInvalidToken
	}
	if err != nil {
		return AuthResult{}, err
	}
	if !user.IsActive {
		return AuthResult{}, domain.ErrInvalidToken
	}
	pair, err := s.tokens.IssuePair(user)
	if err != nil {
		return AuthResult{}, err
	}
	next := domain.RefreshSession{
		ID: pair.RefreshSessionID, UserID: user.ID,
		TokenHash: TokenHash(pair.RefreshToken), ExpiresAt: pair.RefreshExpiresAt,
	}
	if err = s.repository.RotateRefreshSession(ctx, sessionID, TokenHash(rawRefreshToken), next); err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Pair: pair}, nil
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	claims, err := s.tokens.Parse(rawRefreshToken, RefreshToken)
	if err != nil {
		return nil
	}
	_, sessionID, err := IDsFromClaims(claims)
	if err != nil {
		return nil
	}
	return s.repository.RevokeRefreshSession(ctx, sessionID, TokenHash(rawRefreshToken))
}

func (s *Service) createSession(ctx context.Context, user domain.User) (AuthResult, error) {
	pair, err := s.tokens.IssuePair(user)
	if err != nil {
		return AuthResult{}, err
	}
	session := domain.RefreshSession{
		ID: pair.RefreshSessionID, UserID: user.ID,
		TokenHash: TokenHash(pair.RefreshToken), ExpiresAt: pair.RefreshExpiresAt,
	}
	if err = s.repository.CreateRefreshSession(ctx, session); err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Pair: pair}, nil
}

func normalizeEmail(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 254 {
		return "", fmt.Errorf("%w: invalid email", domain.ErrInvalidInput)
	}
	return value, nil
}

func validatePassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < 8 || len(password) > 72 {
		return fmt.Errorf("%w: password must contain at least 8 characters and at most 72 bytes", domain.ErrInvalidInput)
	}
	return nil
}
