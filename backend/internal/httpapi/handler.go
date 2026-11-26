package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const refreshCookieName = "refresh_token"

type UserReader interface {
	UserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
}

type HealthChecker interface {
	Ping(ctx context.Context) error
}

type Handler struct {
	authService  *auth.Service
	users        UserReader
	health       HealthChecker
	cookieSecure bool
}

func NewHandler(authService *auth.Service, users UserReader, health HealthChecker, cookieSecure bool) *Handler {
	return &Handler{
		authService: authService, users: users, health: health,
		cookieSecure: cookieSecure,
	}
}

type credentialsRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registrationRequest struct {
	credentialsRequest
	DisplayName string `json:"displayName" binding:"required"`
}

type authResponse struct {
	AccessToken string      `json:"accessToken"`
	TokenType   string      `json:"tokenType"`
	ExpiresIn   int64       `json:"expiresIn"`
	User        domain.User `json:"user"`
}

func (h *Handler) Register(c *gin.Context) {
	var request registrationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		abort(c, http.StatusBadRequest, codeValidationError, "email, password and displayName are required")
		return
	}
	result, err := h.authService.Register(c.Request.Context(), request.Email, request.Password, request.DisplayName)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailAlreadyUsed):
			abort(c, http.StatusConflict, codeStateConflict, "email is already registered")
		case errors.Is(err, domain.ErrInvalidInput):
			abort(c, http.StatusBadRequest, codeValidationError, err.Error())
		default:
			internalError(c)
		}
		return
	}
	h.setRefreshCookie(c, result.Pair.RefreshToken, result.Pair.RefreshExpiresAt)
	c.JSON(http.StatusCreated, h.authResponse(result))
}

func (h *Handler) Login(c *gin.Context) {
	var request credentialsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		abort(c, http.StatusBadRequest, codeValidationError, "email and password are required")
		return
	}
	result, err := h.authService.Login(c.Request.Context(), request.Email, request.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredential) {
			abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "email or password is incorrect")
			return
		}
		internalError(c)
		return
	}
	h.setRefreshCookie(c, result.Pair.RefreshToken, result.Pair.RefreshExpiresAt)
	c.JSON(http.StatusOK, h.authResponse(result))
}

func (h *Handler) Refresh(c *gin.Context) {
	raw, err := c.Cookie(refreshCookieName)
	if err != nil || raw == "" {
		abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "refresh token is required")
		return
	}
	result, err := h.authService.Refresh(c.Request.Context(), raw)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidToken) {
			h.clearRefreshCookie(c)
			abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "refresh token is invalid or expired")
			return
		}
		internalError(c)
		return
	}
	h.setRefreshCookie(c, result.Pair.RefreshToken, result.Pair.RefreshExpiresAt)
	c.JSON(http.StatusOK, h.authResponse(result))
}

func (h *Handler) Logout(c *gin.Context) {
	if raw, err := c.Cookie(refreshCookieName); err == nil && raw != "" {
		if err = h.authService.Logout(c.Request.Context(), raw); err != nil {
			internalError(c)
			return
		}
	}
	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	principal, ok := principalFrom(c)
	if !ok {
		abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "authentication is required")
		return
	}
	user, err := h.users.UserByID(c.Request.Context(), principal.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "user no longer exists")
			return
		}
		internalError(c)
		return
	}
	if !user.IsActive {
		abort(c, http.StatusForbidden, codeInsufficientPermissions, "user is inactive")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) AdminProbe(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "admin access granted"})
}

func (h *Handler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.health.Ping(ctx); err != nil {
		abort(c, http.StatusServiceUnavailable, codeInternalServerError, "database is unavailable")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) authResponse(result auth.AuthResult) authResponse {
	return authResponse{
		AccessToken: result.Pair.AccessToken, TokenType: "Bearer",
		ExpiresIn: int64(result.Pair.AccessTTL / time.Second), User: result.User,
	}
}

func (h *Handler) setRefreshCookie(c *gin.Context, token string, expiresAt time.Time) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: refreshCookieName, Value: token, Path: "/api/v1/auth",
		MaxAge: int(time.Until(expiresAt).Seconds()), Expires: expiresAt,
		HttpOnly: true, Secure: h.cookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) clearRefreshCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: refreshCookieName, Value: "", Path: "/api/v1/auth",
		MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: true,
		Secure: h.cookieSecure, SameSite: http.SameSiteStrictMode,
	})
}
