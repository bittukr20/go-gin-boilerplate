package typeParser

import (
	"net/http"

	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"

	"github.com/gin-gonic/gin"
)

func GetContextData[T any](c *gin.Context) (
	*commonentities.LogTrace,
	*T,
	bool,
) {
	logTraceUnParsed, _ := c.Get("logTrace")
	logTrace, ok := logTraceUnParsed.(*commonentities.LogTrace)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse logTrace"})
		return nil, nil, false
	}

	parsedBody, exists := c.Get("parsedBody")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get parsed body"})
		return nil, nil, false
	}

	body, ok := parsedBody.(*T)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid request body type"})
		return nil, nil, false
	}

	return logTrace, body, true
}

// GetLogTrace returns the logTrace for endpoints without a request body (GET, DELETE).
func GetLogTrace(c *gin.Context) (*commonentities.LogTrace, bool) {
	logTraceUnParsed, _ := c.Get("logTrace")
	logTrace, ok := logTraceUnParsed.(*commonentities.LogTrace)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse logTrace"})
		return nil, false
	}
	return logTrace, true
}

// GetQueryData returns the logTrace and the query DTO stored by ParseAndValidateQuery.
func GetQueryData[T any](c *gin.Context) (*commonentities.LogTrace, *T, bool) {
	logTrace, ok := GetLogTrace(c)
	if !ok {
		return nil, nil, false
	}

	parsedQuery, exists := c.Get("parsedQuery")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get parsed query"})
		return nil, nil, false
	}

	query, ok := parsedQuery.(*T)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid query type"})
		return nil, nil, false
	}
	return logTrace, query, true
}
