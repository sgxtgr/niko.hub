package httpapi

import (
	"context"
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
	routes := router.Group("/internal/chat", Authenticate(tokens), RequireRoles(domain.RoleStudent))

	routes.GET("/session", func(c *gin.Context) {
		principal, ok := principalFrom(c)
		if !ok || principal.UserID == uuid.Nil {
			abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "unauthorized")
			return
		}
		c.Status(http.StatusNoContent)
	})

	routes.POST("/hint", func(c *gin.Context) {
		var request chatRequest
		if !readJSON(c, &request) || request.SessionID == uuid.Nil ||
			len(request.QuestionID) == 0 || len(request.QuestionID) > 256 ||
			request.HintLevel < 1 || request.HintLevel > 4 ||
			len(request.Text) > 4000 || strings.TrimSpace(request.Text) == "" {
			badInput(c, "invalid hint request")
			return
		}
		ctx := c.Request.Context()

		targetQuestion := kim.Question{
			ID:     request.QuestionID,
			Topic:  "Деловой английский и финансовая грамотность",
			Prompt: "Задание: Курсы делового английского языка стоят 36 000 рублей. У Артура накоплено 16 000 рублей. Какую сумму кредита необходимо взять Артуру, чтобы оплатить обучение?",
		}

		if key != "" && folder != "" {
			aiHint, err := generateHint(ctx, yandexClient, key, folder, targetQuestion, request)
			if err == nil && strings.TrimSpace(aiHint) != "" {
				c.JSON(http.StatusOK, gin.H{"text": aiHint})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{"text": "Подумай, какова разница между полной стоимостью курса (36 000 руб.) и накоплениями Артура (16 000 руб.)."})
	})
}
