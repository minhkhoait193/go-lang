package middleware

import (
	"os"

	"github.com/gin-gonic/gin"
)

func ApiKeyMiddleware() gin.HandlerFunc {
	// Lay API key mong doi tu bien moi truong de cau hinh linh hoat theo moi truong chay.
	expecedKey := os.Getenv("API_KEY")
	if expecedKey == "" {
		// Neu chua cau hinh API_KEY thi dung gia tri mac dinh cho moi truong dev/test.
		expecedKey = "secret"
	}
	return func(c *gin.Context) {
		// Doc API key ma client gui len thong qua header x-api-key.
		apikey := c.GetHeader("x-api-key")
		if apikey == "" {
			// Tu choi request neu client khong gui API key.
			c.JSON(401, gin.H{
				"error": "API key is required",
			})
			c.Abort()
			return
		}
		if apikey != expecedKey {
			// Tu choi request neu API key khong khop voi key duoc cau hinh.
			c.JSON(401, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}
		// API key hop le, cho phep request di tiep den handler tiep theo.
		c.Next()

	}
}
