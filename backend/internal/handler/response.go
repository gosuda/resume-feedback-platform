package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type ErrorCode string

const (
	ErrCodeBadRequest      ErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized    ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden       ErrorCode = "FORBIDDEN"
	ErrCodeNotFound        ErrorCode = "NOT_FOUND"
	ErrCodeConflict        ErrorCode = "CONFLICT"
	ErrCodeValidation      ErrorCode = "VALIDATION_ERROR"
	ErrCodeInternal        ErrorCode = "INTERNAL_ERROR"
	ErrCodeLimitExceeded   ErrorCode = "LIMIT_EXCEEDED"
	ErrCodeConsentRequired ErrorCode = "CONSENT_REQUIRED"
)

type ErrorResponse struct {
	Code    ErrorCode              `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

func NewError(code ErrorCode, message string) *ErrorResponse {
	return &ErrorResponse{
		Code:    code,
		Message: message,
	}
}

func (e *ErrorResponse) WithDetails(details map[string]interface{}) *ErrorResponse {
	e.Details = details
	return e
}

func BadRequest(c echo.Context, message string) error {
	return c.JSON(http.StatusBadRequest, NewError(ErrCodeBadRequest, message))
}

func Unauthorized(c echo.Context, message string) error {
	return c.JSON(http.StatusUnauthorized, NewError(ErrCodeUnauthorized, message))
}

func Forbidden(c echo.Context, message string) error {
	return c.JSON(http.StatusForbidden, NewError(ErrCodeForbidden, message))
}

func NotFound(c echo.Context, message string) error {
	return c.JSON(http.StatusNotFound, NewError(ErrCodeNotFound, message))
}

func Conflict(c echo.Context, message string) error {
	return c.JSON(http.StatusConflict, NewError(ErrCodeConflict, message))
}

func ValidationError(c echo.Context, message string, details map[string]interface{}) error {
	return c.JSON(http.StatusBadRequest, NewError(ErrCodeValidation, message).WithDetails(details))
}

func InternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, NewError(ErrCodeInternal, "An internal error occurred"))
}

func LimitExceeded(c echo.Context, message string) error {
	return c.JSON(http.StatusUnprocessableEntity, NewError(ErrCodeLimitExceeded, message))
}

type SuccessResponse struct {
	Data interface{} `json:"data,omitempty"`
}

func Success(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, data)
}

func Created(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusCreated, data)
}

func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
