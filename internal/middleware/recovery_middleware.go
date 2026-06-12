package middleware

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func RecoveryMiddleware(recoveryLogger *zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				stack := debug.Stack()
				recoveryLogger.Error().
					Str("Path", c.Request.URL.Path).
					Str("Stack-at", ExtractFirstAppStackLine(stack)).
					Str("Stack", string(stack)).
					Str("ClientIP", c.ClientIP()).
					Str("Panic", fmt.Sprintf("%v", r)).
					Str("Method", c.Request.Method).
					Msg("PANIC")

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error":  "Internal server error",
					"status": "lỗi hệ thống",
				})
			}
		}()
		c.Next()
	}
}

var stacklineRegex = regexp.MustCompile(`(.+?\.go:\d+|panic.*|runtime.*)`)

func ExtractFirstAppStackLine(stack []byte) string {

	lines := bytes.Split(stack, []byte("\n")) //tách stack thành từng dòng

	for _, line := range lines {
		if bytes.Contains(line, []byte(".go")) &&
			!bytes.Contains(line, []byte("/runtime/")) &&
			!bytes.Contains(line, []byte("/debug/")) &&
			!bytes.Contains(line, []byte("recovery_middleware.go")) {

			cleanLine := strings.TrimSpace(string(line))
			matched := stacklineRegex.FindStringSubmatch(cleanLine)
			fmt.Printf("----------->>>>>>>>>>>>>>%+v", matched)
			if len(matched) > 1 {
				return matched[1] // Chỉ lấy phần captured group (file:line)
			}
			return cleanLine
		}
	}

	return "" // Không tìm thấy dòng stack
}
