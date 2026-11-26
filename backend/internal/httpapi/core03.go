package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"niko-hub/core-service/internal/domain"
	"niko-hub/core-service/internal/exam"
	"niko-hub/core-service/internal/kim"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Core03Repository interface {
	UserReader
	TestForStudent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (domain.TestVersion, error)
	StartTestSession(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) (domain.TestSession, error)
	SubmitTest(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, []domain.SubmittedAnswer, int, string) (domain.Submission, error)
	GradeSubmission(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, []domain.Grade) (domain.Submission, error)
	ClassStats(context.Context, uuid.UUID, uuid.UUID) (domain.ClassStats, error)
}

type Core03 struct {
	repo Core03Repository
	kim  *kim.Reader
}

func NewCore03(repo Core03Repository, reader *kim.Reader) *Core03 {
	return &Core03{repo: repo, kim: reader}
}

func (h *Core03) mount(routes *gin.RouterGroup) {
	student := routes.Group("", RequireRoles(domain.RoleStudent), h.requireActive)
	student.POST("/tests/:test_id/sessions", RequireIdempotencyKey(), h.startSession)
	student.POST("/tests/:test_id/submit", RequireIdempotencyKey(), h.submitTest)

	teacher := routes.Group("", RequireRoles(domain.RoleTeacher), h.requireActive)
	teacher.POST("/submissions/:sub_id/grade", RequireIdempotencyKey(), h.gradeSubmission)
	teacher.GET("/classes/:class_id/stats", h.classStats)
}

func (h *Core03) requireActive(c *gin.Context) {
	principal, _ := principalFrom(c)
	user, err := h.repo.UserByID(c.Request.Context(), principal.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		abort(c, http.StatusUnauthorized, codeUnauthorizedAccess, "user no longer exists")
		return
	}
	if err != nil {
		internalError(c)
		return
	}
	if !user.IsActive || user.Role != principal.Role {
		abort(c, http.StatusForbidden, codeInsufficientPermissions, "account cannot use this route")
		return
	}
	c.Next()
}

func (h *Core03) startSession(c *gin.Context) {
	test, ok := idParam(c, "test_id")
	if !ok {
		return
	}
	var request struct {
		Mode string `json:"mode"`
	}
	if !readJSON(c, &request) || (request.Mode != string(exam.ModePractice) && request.Mode != string(exam.ModeSimulation)) {
		badInput(c, "mode must be practice or simulation")
		return
	}
	principal, _ := principalFrom(c)
	session, err := h.repo.StartTestSession(c.Request.Context(), principal.UserID, test, requestKey(c), request.Mode)
	if !core03Error(c, err) {
		c.JSON(http.StatusCreated, session)
	}
}

type submitAnswerRequest struct {
	QuestionID string `json:"questionId"`
	Value      any    `json:"value"`
}

func (h *Core03) submitTest(c *gin.Context) {
	test, ok := idParam(c, "test_id")
	if !ok {
		return
	}
	var request struct {
		SessionID uuid.UUID              `json:"sessionId"`
		Answers   []submitAnswerRequest  `json:"answers"`
	}
	if !readJSON(c, &request) || request.SessionID == uuid.Nil {
		badInput(c, "sessionId and answers are required")
		return
	}
	principal, _ := principalFrom(c)
	version, err := h.repo.TestForStudent(c.Request.Context(), test, principal.UserID, request.SessionID)
	if core03Error(c, err) || h.kim == nil {
		if h.kim == nil {
			internalError(c)
		}
		return
	}
	grading, err := h.kim.Grading(c.Request.Context(), version)
	if err != nil {
		internalError(c)
		return
	}
	answers := make(map[string]any, len(request.Answers))
	stored := make([]domain.SubmittedAnswer, 0, len(request.Answers))
	questions := make(map[string]exam.Question, len(grading.Questions))
	for _, question := range grading.Questions {
		questions[question.ID] = question
	}
	for _, answer := range request.Answers {
		question, exists := questions[answer.QuestionID]
		if !exists || strings.TrimSpace(answer.QuestionID) == "" {
			badInput(c, "answer contains an unknown questionId")
			return
		}
		answers[answer.QuestionID] = answer.Value
		answerType := "short"
		var autoScore *int
		if question.Grading.Mode == "manual" {
			answerType = "extended"
		} else {
			zero := 0
			if equal, _ := grading.Grade(map[string]any{answer.QuestionID: answer.Value}, nil); equal.ByQuestion[answer.QuestionID] > 0 {
				zero = equal.ByQuestion[answer.QuestionID]
			}
			autoScore = &zero
		}
		stored = append(stored, domain.SubmittedAnswer{QuestionID: answer.QuestionID, Value: answer.Value, AnswerType: answerType, AutoScore: autoScore})
	}
	result, err := grading.Grade(answers, nil)
	if err != nil {
		internalError(c)
		return
	}
	submission, err := h.repo.SubmitTest(c.Request.Context(), principal.UserID, test, requestKey(c), request.SessionID, stored, result.PrimaryScore, result.Status)
	if !core03Error(c, err) {
		c.JSON(http.StatusOK, submission)
	}
}

func (h *Core03) gradeSubmission(c *gin.Context) {
	submission, ok := idParam(c, "sub_id")
	if !ok {
		return
	}
	var request struct {
		Grades []domain.Grade `json:"grades"`
	}
	if !readJSON(c, &request) || len(request.Grades) == 0 {
		badInput(c, "grades are required")
		return
	}
	principal, _ := principalFrom(c)
	result, err := h.repo.GradeSubmission(c.Request.Context(), principal.UserID, requestKey(c), submission, request.Grades)
	if !core03Error(c, err) {
		c.JSON(http.StatusOK, result)
	}
}

func (h *Core03) classStats(c *gin.Context) {
	class, ok := idParam(c, "class_id")
	if !ok {
		return
	}
	principal, _ := principalFrom(c)
	result, err := h.repo.ClassStats(c.Request.Context(), principal.UserID, class)
	if !core03Error(c, err) {
		c.JSON(http.StatusOK, result)
	}
}

func core03Error(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, domain.ErrNotFound):
		abort(c, http.StatusNotFound, codeResourceNotFound, "resource was not found")
	case errors.Is(err, domain.ErrForbidden):
		abort(c, http.StatusForbidden, codeInsufficientPermissions, "access to this resource is denied")
	case errors.Is(err, domain.ErrConflict):
		abort(c, http.StatusConflict, codeStateConflict, "session state or idempotency key conflicts")
	case errors.Is(err, domain.ErrInvalidInput):
		badInput(c, "invalid request")
	default:
		internalError(c)
	}
	return true
}
