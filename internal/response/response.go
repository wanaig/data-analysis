package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse 是统一响应结构。
type APIResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	TraceID string `json:"traceId"`
}

// Success 返回成功响应，HTTP 状态码固定为 200。
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, APIResponse{
		Code:    0,
		Message: "success",
		Data:    data,
		TraceID: traceID(c),
	})
}

// Error 返回失败响应，业务错误码和 HTTP 状态码可分别控制。
func Error(c *gin.Context, status int, code int, message string) {
	c.JSON(status, APIResponse{
		Code:    code,
		Message: message,
		Data:    gin.H{},
		TraceID: traceID(c),
	})
}

// traceID 从 Gin Context 读取当前请求的 traceId。
func traceID(c *gin.Context) string {
	if value, exists := c.Get("traceId"); exists {
		if id, ok := value.(string); ok {
			return id
		}
	}
	return ""
}
