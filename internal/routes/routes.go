package routes

//router tổng quát toàn bộ

import (
	"user-management-api/internal/middleware"
	"user-management-api/internal/utils"
	"user-management-api/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type AllRoutes interface {
	RegisterRoutes(router *gin.RouterGroup)
}

func RegisterAllRoutes(router *gin.Engine, routes ...AllRoutes) {
	HTTPLogger := NewLoggerWithPath("internal/logs/http.log", "info")
	RecoveryLogger := NewLoggerWithPath("internal/logs/recovery.log", "WARNING")
	RateLimitLogger := NewLoggerWithPath("internal/logs/ratelimit.log", "WARNING")

	router.Use(
		middleware.RateLimitingMiddleware(RateLimitLogger),
		middleware.LoggerMiddleware(HTTPLogger),
		middleware.RecoveryMiddleware(RecoveryLogger),
		middleware.ApiKeyMiddleware(),
		middleware.AuthMiddleware(),
	)
	v1api := router.Group("/api/v1")

	for _, r := range routes {
		r.RegisterRoutes(v1api)
	}
}

func NewLoggerWithPath(path string, level string) *zerolog.Logger {
	config := logger.LoggerConfig{
		Level:      level,
		Filename:   path,
		MaxSize:    1, // megabytes
		MaxBackups: 5,
		MaxAge:     7,    //days
		Compress:   true, // disabled by default
		IsDev:      utils.GetEnv("APP_ENV", "production"),
	}
	return logger.NewLogger(config)

}
