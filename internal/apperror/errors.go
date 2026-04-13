package apperror

import "fmt"

// 业务错误码，会透传到 API 响应的 code 字段。
const (
	CodeSuccess        = 0
	CodeParamInvalid   = 40001
	CodeDateInvalid    = 40002
	CodeEnumInvalid    = 40003
	CodeHospitalAbsent = 40401
	CodeInternal       = 50000
)

// AppError 统一封装业务错误码、用户可读消息、原始错误。
type AppError struct {
	Code    int
	Message string
	Err     error
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// New 创建一个不包含内部错误的 AppError。
func New(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Wrap 创建一个带内部错误的 AppError。
func Wrap(code int, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}
