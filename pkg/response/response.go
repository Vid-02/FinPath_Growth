// Package response provides HTTP response helpers
package response

import (
	"time"

	"github.com/gin-gonic/gin"
)

// Response is the standard API response format
type Response struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     *ErrorInfo  `json:"error,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// ErrorInfo contains error details
type ErrorInfo struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Success sends a successful response
func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Response{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// Error sends an error response
func Error(c *gin.Context, status int, message string, details interface{}) {
	errInfo := &ErrorInfo{
		Message: message,
	}

	if details != nil {
		if s, ok := details.(string); ok {
			errInfo.Details = s
		}
	}

	c.JSON(status, Response{
		Success:   false,
		Error:     errInfo,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// ErrorWithCode sends an error response with a code
func ErrorWithCode(c *gin.Context, status int, code, message string, details string) {
	c.JSON(status, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: details,
		},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}
