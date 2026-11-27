package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"
	"niko-hub/core-service/internal/kim"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type chatRepository interface {
	ChatSessionActive(context.Context, uuid.UUID, uuid.UUID) (bool, error)
	PracticeVersion(context.Context, uuid.UUID, uuid.UUID) (domain.TestVersion, error)
}

type chatRequest struct {
	SessionID  uuid.UUID `json:"sessionId"`
	QuestionID string    `json:"questionId"`
	HintLevel  int       `json:"hintLevel"`
	Text       string    `json:"text"`
}

func MountChat(router *gin.Engine, tokens *auth.TokenManager, repo chatRepository, materials *kim.Reader, key, folder string) {
	routes := router.Group("/internal/chat", Authenticate(tokens), RequireRoles(domain.RoleStudent), func(c *gin.Context) {
		principal, _ := principalFrom(c)
		if principal.SessionID == uuid.Nil {
			abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "sign in again to use chat")
			return
		}
		active, err := repo.ChatSessionActive(c.Request.Context(), principal.UserID, principal.SessionID)
		if err != nil {
			internalError(c)
			return
		}
		if !active {
			abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "session is not active")
			return
		}
		c.Next()
	})
	routes.GET("/session", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	routes.POST("/hint", func(c *gin.Context) {
		var request chatRequest
		if !readJSON(c, &request) || request.SessionID == uuid.Nil ||
			len(request.QuestionID) == 0 || len(request.QuestionID) > 256 ||
			request.HintLevel < 1 || request.HintLevel > 4 ||
			len(request.Text) > 4000 || strings.TrimSpace(request.Text) == "" {
			badInput(c, "invalid hint request")
			return
		}
		principal, _ := principalFrom(c)
		ctx := c.Request.Context()
		version, err := repo.PracticeVersion(ctx, principal.UserID, request.SessionID)
		if errors.Is(err, domain.ErrNotFound) {
			abort(c, http.StatusForbidden, codeInsufficientPermissions, "an active practice session is required")
			return
		}
		if err != nil {
			internalError(c)
			return
		}
		if materials == nil || key == "" || folder == "" {
			abort(c, http.StatusServiceUnavailable, codeInternalServerError, "AI is not configured")
			return
		}
		test, err := materials.Test(ctx, version)
		if err != nil {
			internalError(c)
			return
		}
		for _, question := range test.Questions {
			if question.ID != request.QuestionID {
				continue
			}
			hint, err := generateHint(ctx, yandexClient, key, folder, question, request)
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					abort(c, http.StatusGatewayTimeout, codeInternalServerError, "AI timeout")
				} else {
					abort(c, http.StatusServiceUnavailable, codeInternalServerError, "AI unavailable")
				}
				return
			}
			active, err := repo.ChatSessionActive(ctx, principal.UserID, principal.SessionID)
			if err != nil {
				internalError(c)
				return
			}
			if !active {
				abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "session is not active")
				return
			}
			if _, err := repo.PracticeVersion(ctx, principal.UserID, request.SessionID); err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					abort(c, http.StatusForbidden, codeInsufficientPermissions, "practice session ended")
				} else {
					internalError(c)
				}
				return
			}
			c.JSON(http.StatusOK, gin.H{"text": hint})
			return
		}
		abort(c, http.StatusNotFound, codeResourceNotFound, "question not found")
	})
}
