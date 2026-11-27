package errorhandler

import (
	"errors"
	"io"
	"net/http"

	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CustomErrorHandler turns the last error set with c.Error(err) into a JSON response.
// A *CustomError keeps its own status and body. Any other error becomes a 500 and is logged.
func CustomErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		lastError := c.Errors.Last()
		if lastError == nil {
			return
		}

		var customErr *CustomError
		if !errors.As(lastError.Err, &customErr) {
			logger.Log.Error("Unhandled error", zap.Error(lastError.Err))
			customErr = CreateInternalServerError("Something went wrong")
		}
		c.AbortWithStatusJSON(customErr.StatusCode, gin.H{"errors": customErr.Errors})
	}
}

// PanicRecovery replaces gin.Recovery(): a panic is logged and answered in the standard error format.
func PanicRecovery() gin.HandlerFunc {
	// The panic is logged as JSON below, so gin's own plain-text stack dump is discarded
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered interface{}) {
		logger.Log.Error("Panic recovered", zap.Any("panic", recovered), zap.Stack("stack"))
		customErr := CreateInternalServerError("Something went wrong")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"errors": customErr.Errors})
	})
}
