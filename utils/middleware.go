package utils

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func ReqLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		requestID := c.GetString(REQ_ID)
		slog.Info("req",
			"method", colorizeMethod(c.Request.Method),
			"path", c.Request.URL.Path,
			"status", colorizeStatus(c.Writer.Status()),
			"duration", colorizeDim(time.Since(start)),
			// "remote", c.ClientIP(),
			// "bytes", c.Writer.Size(),
			// "user_agent", c.Request.UserAgent(),
			"request_id", colorizeDim(requestID),
		)
	}
}

func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}

func ReqID() gin.HandlerFunc {
	return func(c *gin.Context) {
		var b [16]byte
		rand.Read(b[:])
		requestID := hex.EncodeToString(b[:])

		c.Set(REQ_ID, requestID)
		c.Header(REQ_ID, requestID)
		c.Next()
	}
}
