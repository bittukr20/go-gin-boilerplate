package appmiddlewares

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bittukr20/go-gin-boilerplate/app/config"
	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// captureLogs replaces the logger and returns the entries written during the test.
func captureLogs(t *testing.T) *observer.ObservedLogs {
	t.Helper()
	core, logs := observer.New(zapcore.InfoLevel)
	logger.Log = zap.New(core)
	return logs
}

func setLogRequestBodyInResponse(t *testing.T, enabled string) {
	t.Helper()
	for _, name := range []string{"PORT", "DB_LOG_LEVEL", "DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "DB_MIN_CONNECTION", "DB_MAX_CONNECTION"} {
		t.Setenv(name, "1")
	}
	t.Setenv("LOG_REQUEST_BODY_IN_RESPONSE", enabled)
	config.LoadConfig()
}

func newRouter(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestLogger(), ResponseLogger())
	router.POST("/test", handler)
	router.GET("/health", handler)
	return router
}

func okHandler(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }

func logLineAsJSON(t *testing.T, logs *observer.ObservedLogs, message string) string {
	t.Helper()
	entries := logs.FilterMessage(message).All()
	require.Len(t, entries, 1, "expected one %q log line", message)
	encoded, err := json.Marshal(entries[0].ContextMap())
	require.NoError(t, err)
	return string(encoded)
}

func TestRequestLogger_PutsTheTraceHeadersInTheContext(t *testing.T) {
	captureLogs(t)
	var captured *commonentities.LogTrace
	router := newRouter(func(c *gin.Context) {
		value, _ := c.Get("logTrace")
		captured = value.(*commonentities.LogTrace)
		c.String(http.StatusOK, "ok")
	})
	request := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"a":1}`))
	request.Header.Set("x-request-id", "req-1")
	request.Header.Set("x-user-journey-id", "journey-1")
	request.Header.Set("authorization", "not a trace header")

	router.ServeHTTP(httptest.NewRecorder(), request)

	assert.Equal(t, commonentities.LogTrace{"x-request-id": "req-1", "x-user-journey-id": "journey-1"}, *captured)
}

func TestRequestLogger_GeneratesARequestIDAndReturnsItInTheResponse(t *testing.T) {
	captureLogs(t)
	recorder := httptest.NewRecorder()

	newRouter(okHandler).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{}`)))

	assert.NotEmpty(t, recorder.Header().Get("x-request-id"))
}

func TestRequestLogger_KeepsTheRequestIDFromTheCaller(t *testing.T) {
	captureLogs(t)
	request := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{}`))
	request.Header.Set("x-request-id", "from-gateway")
	recorder := httptest.NewRecorder()

	newRouter(okHandler).ServeHTTP(recorder, request)

	assert.Equal(t, "from-gateway", recorder.Header().Get("x-request-id"))
}

func TestRequestLogger_LeavesTheBodyReadableForTheHandler(t *testing.T) {
	captureLogs(t)
	var received string
	router := newRouter(func(c *gin.Context) {
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		received = string(bodyBytes)
		c.Status(http.StatusOK)
	})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"a":1}`)))

	assert.Equal(t, `{"a":1}`, received)
}

func TestLogging_NeverWritesSecretsToTheLogs(t *testing.T) {
	logs := captureLogs(t)
	router := newRouter(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"access_token": "response-secret", "name": "Ravi"})
	})
	request := httptest.NewRequest(http.MethodPost, "/test?otp=query-secret&page=2",
		strings.NewReader(`{"name":"Ravi","password":"body-secret","nested":{"pin":"1234"}}`))
	request.Header.Set("Authorization", "Bearer header-secret")
	request.Header.Set("Cookie", "session=cookie-secret")

	router.ServeHTTP(httptest.NewRecorder(), request)

	allLogs := logLineAsJSON(t, logs, "Incoming Request") + logLineAsJSON(t, logs, "Server Response")
	for _, secret := range []string{"body-secret", "header-secret", "cookie-secret", "query-secret", "response-secret", "1234"} {
		assert.NotContains(t, allLogs, secret)
	}
	assert.Contains(t, allLogs, "Ravi")
	assert.Contains(t, allLogs, "****")
}

func TestResponseLogger_LogsTheResponseBodyAndStatus(t *testing.T) {
	logs := captureLogs(t)

	newRouter(okHandler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{}`)))

	responseLog := logLineAsJSON(t, logs, "Server Response")
	assert.Contains(t, responseLog, `"status_code":200`)
	assert.Contains(t, responseLog, `"ok":true`)
}

func TestResponseLogger_DoesNotRepeatTheRequestBodyByDefault(t *testing.T) {
	logs := captureLogs(t)
	setLogRequestBodyInResponse(t, "false")

	newRouter(okHandler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"marker":"abc"}`)))

	assert.NotContains(t, logLineAsJSON(t, logs, "Server Response"), `"marker"`)
}

func TestResponseLogger_RepeatsTheRedactedRequestBodyWhenTheFlagIsOn(t *testing.T) {
	logs := captureLogs(t)
	setLogRequestBodyInResponse(t, "true")
	t.Cleanup(func() { setLogRequestBodyInResponse(t, "false") })

	newRouter(okHandler).ServeHTTP(httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"marker":"abc","password":"body-secret"}`)))

	responseLog := logLineAsJSON(t, logs, "Server Response")
	assert.Contains(t, responseLog, `"marker":"abc"`)
	assert.NotContains(t, responseLog, "body-secret")
}

func TestLogging_SkipsTheHealthEndpoint(t *testing.T) {
	logs := captureLogs(t)
	router := newRouter(okHandler)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)

	router.ServeHTTP(httptest.NewRecorder(), request)

	assert.Equal(t, 0, logs.Len())
}
