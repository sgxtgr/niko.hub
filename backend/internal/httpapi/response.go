package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	codeValidationError         = "VALIDATION_ERROR"
	codeUnauthorizedAccess      = "UNAUTHORIZED_ACCESS"
	codeMissingIdempotencyKey   = "MISSING_IDEMPOTENCY_KEY"
	codeInsufficientPermissions = "INSUFFICIENT_PERMISSIONS"
	codeStateConflict           = "STATE_CONFLICT"
	codeResourceNotFound        = "RESOURCE_NOT_FOUND"
	codeInternalServerError     = "INTERNAL_SERVER_ERROR"
)

type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

func abort(c *gin.Context, status int, code, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, problem{
		Type: "about:blank", Title: http.StatusText(status), Status: status, Code: code, Detail: detail,
	})
}

func internalError(c *gin.Context) {
	abort(c, http.StatusInternalServerError, codeInternalServerError, "internal server error")
}
