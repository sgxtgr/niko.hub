package httpapi

import (
	"net/http"
	"strings"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	principalKey      = "principal"
	idempotencyKey    = "idempotency_key"
	requestIDHeader   = "X-Request-ID"
	idempotencyHeader = "Idempotency-Key"
)

type Principal struct {
	UserID uuid.UUID
	Role   domain.Role
}

func LimitRequestBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(requestIDHeader))
		if _, err := uuid.Parse(requestID); err != nil {
			requestID = uuid.NewString()
		}
		c.Header(requestIDHeader, requestID)
		c.Next()
	}
}

func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}
		if _, ok := allowed[origin]; !ok {
			abort(c, http.StatusForbidden, "origin_not_allowed", "request origin is not allowed")
			return
		}
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Request-ID")
		c.Header("Access-Control-Expose-Headers", "X-Request-ID")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func RequireIdempotencyKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := strings.TrimSpace(c.GetHeader(idempotencyHeader))
		if _, err := uuid.Parse(key); err != nil {
			abort(c, http.StatusBadRequest, "invalid_idempotency_key", "Idempotency-Key must be a UUID")
			return
		}
		c.Set(idempotencyKey, key)
		c.Next()
	}
}

func Authenticate(tokens *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, raw, ok := strings.Cut(strings.TrimSpace(c.GetHeader("Authorization")), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(raw) == "" {
			abort(c, http.StatusUnauthorized, "unauthorized", "Bearer access token is required")
			return
		}
		claims, err := tokens.Parse(raw, auth.AccessToken)
		if err != nil {
			abort(c, http.StatusUnauthorized, "unauthorized", "access token is invalid or expired")
			return
		}
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			abort(c, http.StatusUnauthorized, "unauthorized", "access token is invalid")
			return
		}
		c.Set(principalKey, Principal{UserID: userID, Role: claims.Role})
		c.Next()
	}
}

func RequireRoles(roles ...domain.Role) gin.HandlerFunc {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		value, exists := c.Get(principalKey)
		principal, valid := value.(Principal)
		if !exists || !valid {
			abort(c, http.StatusUnauthorized, "unauthorized", "authentication is required")
			return
		}
		if _, ok := allowed[principal.Role]; !ok {
			abort(c, http.StatusForbidden, "forbidden", "insufficient permissions")
			return
		}
		c.Next()
	}
}

func principalFrom(c *gin.Context) (Principal, bool) {
	value, exists := c.Get(principalKey)
	principal, valid := value.(Principal)
	return principal, exists && valid
}
