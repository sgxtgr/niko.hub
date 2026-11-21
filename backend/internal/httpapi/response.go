package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type errorBody struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorBody{Error: apiError{Code: code, Message: message}})
}

func internalError(c *gin.Context) {
	abort(c, http.StatusInternalServerError, "internal_error", "internal server error")
}
