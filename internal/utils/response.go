package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorType string

const (
	ErrorTypeUnknown      ErrorType = "UNKNOWN"
	ErrorTypeBadRequest   ErrorType = "BAD_REQUEST"
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED"
	ErrorTypeNotFound     ErrorType = "NOT_FOUND"
	ErrorTypeConflict     ErrorType = "CONFLICT"
	ErrorTypeInternal     ErrorType = "INTERNAL_SERVER_ERROR"
)

type Error struct {
	Code    ErrorType
	Message string
	Err     error
}

func (e Error) Error() string {
	return e.Message
}
func NewError(code ErrorType, message string) error { //
	return &Error{
		Code:    code,
		Message: message,
	}
}

// wraperror là lỗi hệ thống
func WrapError(code ErrorType, message string, err error) error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

func ResponseError(c *gin.Context, err error) {

	if appErr, ok := err.(*Error); ok == true {
		status := httpStatus(appErr.Code)
		response := gin.H{
			"code":  appErr.Code,
			"error": appErr.Message,
		}
		if appErr.Err != nil {
			response["detail"] = appErr.Err.Error()
		}
		c.JSON(status, response)
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{
		"code": ErrorTypeInternal,

		"error": err.Error(),
	})
}

func ResponseSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{
		"status": "thành công",
		"data":   data,
	})
}
func ResponseStatusCode(c *gin.Context, status int) {
	c.JSON(status, gin.H{
		"status": "thành công",
	})
}

func ResponseValidation(c *gin.Context, data any) {
	c.JSON(http.StatusBadRequest, data)
}

func httpStatus(code ErrorType) int {
	switch code {
	case ErrorTypeBadRequest:
		return http.StatusBadRequest
	case ErrorTypeUnauthorized:
		return http.StatusUnauthorized
	case ErrorTypeNotFound:
		return http.StatusNotFound
	case ErrorTypeConflict:
		return http.StatusConflict
	case ErrorTypeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
