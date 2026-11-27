package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"niko-hub/core-service/internal/domain"
	"niko-hub/core-service/internal/kim"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Core04Repository interface {
	UserReader
	CreateClass(context.Context, uuid.UUID, uuid.UUID, string) (domain.Class, error)
	ListClasses(context.Context, uuid.UUID, int, int) ([]domain.Class, int, error)
	JoinClass(context.Context, uuid.UUID, uuid.UUID, string) (domain.Membership, error)
	ListClassStudents(context.Context, uuid.UUID, uuid.UUID, int, int) ([]domain.ClassStudent, int, error)
	RemoveClassStudent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
	TestForStudent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (domain.TestVersion, error)
	AssetVersionForStudent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (domain.TestVersion, error)
	EnqueueProctorEvents(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, domain.ProctorBatch) (domain.ProctorAccepted, error)
	ListSubmissionEvents(context.Context, uuid.UUID, uuid.UUID, int, int) ([]domain.ProctorEvent, int, error)
}

type Core04 struct {
	repo Core04Repository
	kim  *kim.Reader
}

func NewCore04(repo Core04Repository, reader *kim.Reader) *Core04 {
	return &Core04{repo: repo, kim: reader}
}

func (h *Core04) mount(routes *gin.RouterGroup) {
	teacher := routes.Group("/classes", RequireRoles(domain.RoleTeacher), h.requireActive)
	teacher.POST("", RequireIdempotencyKey(), h.createClass)
	teacher.GET("", h.listClasses)
	teacher.GET("/:class_id/students", h.listStudents)
	teacher.DELETE("/:class_id/students/:student_id", h.removeStudent)
	routes.GET("/submissions/:sub_id/events", RequireRoles(domain.RoleTeacher), h.requireActive, h.listSubmissionEvents)

	student := routes.Group("", RequireRoles(domain.RoleStudent), h.requireActive)
	student.POST("/classes/join", RequireIdempotencyKey(), h.joinClass)
	student.GET("/tests/:test_id", h.getTest)
	student.GET("/tests/:test_id/versions/:version_id/assets/:asset_path", h.getAsset)
	student.POST("/tests/:test_id/events", RequireIdempotencyKey(), h.submitProctorEvents)
}

func (h *Core04) requireActive(c *gin.Context) {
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

func (h *Core04) createClass(c *gin.Context) {
	var request struct {
		Name string `json:"name"`
	}
	if !readJSON(c, &request) {
		badInput(c, "a class name is required")
		return
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || utf8.RuneCountInString(name) > 120 || strings.ContainsRune(name, '\x00') {
		badInput(c, "class name must be 1 to 120 characters")
		return
	}
	p, _ := principalFrom(c)
	class, err := h.repo.CreateClass(c.Request.Context(), p.UserID, requestKey(c), name)
	if !core04Error(c, err) {
		c.JSON(http.StatusCreated, class)
	}
}

func (h *Core04) listClasses(c *gin.Context) {
	limit, offset, ok := pagination(c)
	if !ok {
		return
	}
	p, _ := principalFrom(c)
	classes, total, err := h.repo.ListClasses(c.Request.Context(), p.UserID, limit, offset)
	if !core04Error(c, err) {
		c.JSON(http.StatusOK, gin.H{"classes": nonNil(classes), "limit": limit, "offset": offset, "total": total})
	}
}

var invitePattern = regexp.MustCompile("^[A-Z0-9]{8,32}$")

func (h *Core04) joinClass(c *gin.Context) {
	var request struct {
		Code string `json:"inviteCode"`
	}
	if !readJSON(c, &request) || !invitePattern.MatchString(request.Code) {
		badInput(c, "inviteCode must contain 8 to 32 uppercase letters or digits")
		return
	}
	p, _ := principalFrom(c)
	membership, err := h.repo.JoinClass(c.Request.Context(), p.UserID, requestKey(c), request.Code)
	if !core04Error(c, err) {
		c.JSON(http.StatusOK, membership)
	}
}

func (h *Core04) listStudents(c *gin.Context) {
	class, ok := idParam(c, "class_id")
	if !ok {
		return
	}
	limit, offset, ok := pagination(c)
	if !ok {
		return
	}
	p, _ := principalFrom(c)
	students, total, err := h.repo.ListClassStudents(c.Request.Context(), class, p.UserID, limit, offset)
	if !core04Error(c, err) {
		c.JSON(http.StatusOK, gin.H{"students": nonNil(students), "limit": limit, "offset": offset, "total": total})
	}
}

func (h *Core04) removeStudent(c *gin.Context) {
	class, ok := idParam(c, "class_id")
	if !ok {
		return
	}
	student, ok := idParam(c, "student_id")
	if !ok {
		return
	}
	p, _ := principalFrom(c)
	if !core04Error(c, h.repo.RemoveClassStudent(c.Request.Context(), class, p.UserID, student)) {
		c.Status(http.StatusNoContent)
	}
}

func (h *Core04) getTest(c *gin.Context) {
	test, ok := idParam(c, "test_id")
	if !ok {
		return
	}
	session := uuid.Nil
	if raw, exists := c.GetQuery("sessionId"); exists {
		session, ok = parseID(c, "sessionId", raw)
		if !ok {
			return
		}
	}
	p, _ := principalFrom(c)
	version, err := h.repo.TestForStudent(c.Request.Context(), test, p.UserID, session)
	if core04Error(c, err) || !h.hasReader(c) {
		return
	}
	view, err := h.kim.Test(c.Request.Context(), version)
	if !core04Error(c, err) {
		c.Header("Cache-Control", "private, no-store")
		c.JSON(http.StatusOK, view)
	}
}

func (h *Core04) getAsset(c *gin.Context) {
	test, ok := idParam(c, "test_id")
	if !ok {
		return
	}
	versionID, ok := idParam(c, "version_id")
	if !ok {
		return
	}
	escaped := c.Request.URL.EscapedPath()
	path, err := url.PathUnescape(escaped[strings.LastIndexByte(escaped, '/')+1:])
	if err != nil || !kim.ValidAssetPath(path) {
		badInput(c, "invalid asset path")
		return
	}
	p, _ := principalFrom(c)
	version, err := h.repo.AssetVersionForStudent(c.Request.Context(), test, versionID, p.UserID)
	if core04Error(c, err) || !h.hasReader(c) {
		return
	}
	data, mediaType, err := h.kim.Asset(c.Request.Context(), version, path)
	if !core04Error(c, err) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
		c.Data(http.StatusOK, mediaType, data)
	}
}

func (h *Core04) hasReader(c *gin.Context) bool {
	if h.kim != nil {
		return true
	}
	abort(c, http.StatusInternalServerError, codeInternalServerError, "KIM storage is unavailable")
	return false
}

func (h *Core04) submitProctorEvents(c *gin.Context) {
	test, ok := idParam(c, "test_id")
	if !ok {
		return
	}
	var request domain.ProctorBatch
	if !readJSON(c, &request) || request.SessionID == uuid.Nil || len(request.Events) < 1 || len(request.Events) > 250 {
		badInput(c, "sessionId and 1 to 250 events are required")
		return
	}
	for i, event := range request.Events {
		if !event.Valid() {
			badInput(c, "each event must have a UUID, an allowed type and a valid occurredAt")
			return
		}
		request.Events[i].OccurredAt = event.OccurredAt.UTC()
	}
	p, _ := principalFrom(c)
	accepted, err := h.repo.EnqueueProctorEvents(c.Request.Context(), test, p.UserID, requestKey(c), request)
	if !core04Error(c, err) {
		c.JSON(http.StatusAccepted, accepted)
	}
}

func core04Error(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, domain.ErrNotFound):
		abort(c, http.StatusNotFound, codeResourceNotFound, "resource was not found")
	case errors.Is(err, domain.ErrForbidden):
		abort(c, http.StatusForbidden, codeInsufficientPermissions, "access to this resource is denied")
	case errors.Is(err, domain.ErrConflict):
		abort(c, http.StatusConflict, codeStateConflict, "key has already been used with different data")
	case errors.Is(err, domain.ErrBusinessRule):
		abort(c, http.StatusUnprocessableEntity, "BUSINESS_LOGIC_VIOLATION", "proctoring requires a simulation session")
	case errors.Is(err, domain.ErrInvalidInput):
		badInput(c, "invalid request")
	default:
		internalError(c)
	}
	return true
}

func (h *Core04) listSubmissionEvents(c *gin.Context) {
	submission, ok := idParam(c, "sub_id")
	if !ok {
		return
	}
	limit, offset, ok := pagination(c)
	if !ok {
		return
	}
	p, _ := principalFrom(c)
	events, total, err := h.repo.ListSubmissionEvents(c.Request.Context(), submission, p.UserID, limit, offset)
	if !core04Error(c, err) {
		c.JSON(http.StatusOK, gin.H{"events": nonNil(events), "limit": limit, "offset": offset, "total": total})
	}
}

func badInput(c *gin.Context, message string) {
	abort(c, http.StatusBadRequest, codeValidationError, message)
}

func readJSON(c *gin.Context, target any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if decoder.Decode(target) != nil {
		return false
	}
	var extra json.RawMessage
	return decoder.Decode(&extra) == io.EOF
}

func idParam(c *gin.Context, key string) (uuid.UUID, bool) {
	return parseID(c, key, c.Param(key))
}

func parseID(c *gin.Context, key, value string) (uuid.UUID, bool) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil || len(value) != 36 {
		badInput(c, key+" must be a UUID")
		return uuid.Nil, false
	}
	return id, true
}

func requestKey(c *gin.Context) uuid.UUID {
	key, _ := uuid.Parse(c.GetString(idempotencyKey))
	return key
}

func pagination(c *gin.Context) (int, int, bool) {
	limit, errLimit := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, errOffset := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if errLimit != nil || errOffset != nil || limit < 1 || limit > 100 || offset < 0 {
		badInput(c, "limit must be between 1 and 100 and offset must be non-negative")
		return 0, 0, false
	}
	return limit, offset, true
}

func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}
