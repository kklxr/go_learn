// Package apperror 定义 API 层可识别的结构化错误，供 handler 与 service 共用。
package apperror

import "fmt"

// AppError 携带 HTTP 状态码与业务错误码。
type AppError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

// WithMessage 复制错误并替换提示文案，便于复用同一错误码。
func (e *AppError) WithMessage(msg string) *AppError {
	return &AppError{Status: e.Status, Code: e.Code, Message: msg}
}

var (
	ErrNotFound     = &AppError{Status: 404, Code: "NOT_FOUND", Message: "resource not found"}
	ErrBadRequest   = &AppError{Status: 400, Code: "BAD_REQUEST", Message: "invalid request"}
	ErrConflict     = &AppError{Status: 409, Code: "CONFLICT", Message: "resource conflict"}
	ErrUnauthorized = &AppError{Status: 401, Code: "UNAUTHORIZED", Message: "authentication required"}
	ErrForbidden    = &AppError{Status: 403, Code: "FORBIDDEN", Message: "permission denied"}
)

// Validation 构造参数校验失败错误。
func Validation(msg string) *AppError {
	return &AppError{Status: 400, Code: "VALIDATION_ERROR", Message: msg}
}

// Internal 构造未预期服务器错误。
func Internal(msg string) *AppError {
	if msg == "" {
		msg = "an unexpected error occurred"
	}
	return &AppError{Status: 500, Code: "INTERNAL", Message: msg}
}

// Wrap 给底层错误加前缀，仍返回 500。
func Wrap(prefix string, err error) *AppError {
	return Internal(fmt.Sprintf("%s: %v", prefix, err))
}
