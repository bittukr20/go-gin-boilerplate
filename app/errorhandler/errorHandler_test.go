package errorhandler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func serve(handler gin.HandlerFunc) *httptest.ResponseRecorder {
	logger.Log = zap.NewNop()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(PanicRecovery(), CustomErrorHandler())
	router.GET("/test", handler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/test", nil))
	return recorder
}

func TestCustomErrorHandler_UsesTheStatusAndBodyOfACustomError(t *testing.T) {
	recorder := serve(func(c *gin.Context) { c.Error(CreateNotFoundError("user not found")) })

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"NOT_FOUND","message":"user not found","property":""}]}`, recorder.Body.String())
}

func TestCustomErrorHandler_TurnsAnUnknownErrorInto500WithoutLeakingIt(t *testing.T) {
	recorder := serve(func(c *gin.Context) { c.Error(errors.New("password=secret in connection string")) })

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.NotContains(t, recorder.Body.String(), "secret")
	assert.Contains(t, recorder.Body.String(), "INTERNAL_SERVER_ERROR")
}

func TestCustomErrorHandler_DoesNothingWhenThereIsNoError(t *testing.T) {
	recorder := serve(func(c *gin.Context) { c.String(http.StatusOK, "fine") })

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "fine", recorder.Body.String())
}

func TestPanicRecovery_AnswersAPanicInTheStandardErrorFormat(t *testing.T) {
	recorder := serve(func(c *gin.Context) { panic("boom") })

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Contains(t, recorder.Body.String(), `"code":"INTERNAL_SERVER_ERROR"`)
	assert.NotContains(t, recorder.Body.String(), "boom")
}
