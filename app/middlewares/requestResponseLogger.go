package appmiddlewares

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/bittukr20/go-gin-boilerplate/app/config"
	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"
	"github.com/bittukr20/go-gin-boilerplate/app/redactor"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	requestIDHeader       = "x-request-id"
	healthPath            = "/health"
	contextKeyStartTime   = "requestStartTime"
	contextKeyLogTrace    = "logTrace"
	contextKeyRequestBody = "redactedRequestBody"
)

var traceHeaders = []string{
	requestIDHeader,
	"x-channel-id",
	"x-b3-traceid",
	"x-device-id",
	"x-app-version",
	"x-user-journey-id",
	"x-b3-spanid",
	"x-b3-parentspanid",
	"x-b3-sampled",
	"x-ot-span-context",
	"x-b3-flags",
}

// RequestLogger builds the logTrace, makes sure every request has an x-request-id and logs the
// request. Headers, query parameters and the body are logged with secrets redacted.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(contextKeyStartTime, time.Now())

		if c.Request.URL.Path == healthPath {
			c.Next()
			return
		}

		logTrace := getTraceHeaders(c)
		c.Set(contextKeyLogTrace, logTrace)
		c.Header(requestIDHeader, (*logTrace)[requestIDHeader].(string))

		requestLog := getRequestLogBasic(c)
		requestLog.Body = readRequestBody(c)
		c.Set(contextKeyRequestBody, requestLog.Body)

		logger.Log.Info("Incoming Request",
			zap.Any("request", requestLog),
			zap.Any("log_trace", logTrace),
		)
		c.Next()
	}
}

// ResponseLogger logs the status, the response time and the (redacted) response body.
// The request body is repeated here only when LOG_REQUEST_BODY_IN_RESPONSE=true.
func ResponseLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == healthPath {
			c.Next()
			return
		}

		startTime := getStartTime(c)
		responseBuffer := &bytes.Buffer{}
		c.Writer = &responseWriter{body: responseBuffer, ResponseWriter: c.Writer}

		c.Next()

		logResponse(c, responseBuffer, startTime)
	}
}

// readRequestBody reads the body for logging and puts it back for the handler.
func readRequestBody(c *gin.Context) interface{} {
	if c.Request.Body == nil || c.Request.ContentLength == 0 {
		return nil
	}
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logger.Log.Error("Failed to read request body", zap.Error(err))
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	return redactor.RedactSensitiveData(decodeJSONOrText(bodyBytes))
}

// decodeJSONOrText returns the decoded JSON, or the raw text when the body is not JSON.
func decodeJSONOrText(data []byte) interface{} {
	var decoded interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return string(data)
	}
	return decoded
}

func getStartTime(c *gin.Context) time.Time {
	if startTime, ok := c.Get(contextKeyStartTime); ok {
		return startTime.(time.Time)
	}
	return time.Now()
}

// getRequestLogBasic returns the request without its body. The URL is the path only,
// because query strings can carry secrets. The query values are logged redacted.
func getRequestLogBasic(c *gin.Context) *commonentities.RequestLog {
	requestLog := commonentities.RequestLog{
		URL:        c.Request.URL.Path,
		Method:     c.Request.Method,
		RawHeaders: redactor.RedactSensitiveData(map[string][]string(c.Request.Header)),
	}
	if len(c.Request.URL.Query()) > 0 {
		requestLog.QueryParams = redactor.RedactSensitiveData(map[string][]string(c.Request.URL.Query()))
	}
	return &requestLog
}

// getTraceHeaders collects the trace headers. A request without x-request-id gets a new one.
func getTraceHeaders(c *gin.Context) *commonentities.LogTrace {
	logTrace := make(commonentities.LogTrace)
	for _, headerKey := range traceHeaders {
		if value := c.Request.Header.Get(headerKey); value != "" {
			logTrace[headerKey] = value
		}
	}
	if _, found := logTrace[requestIDHeader]; !found {
		logTrace[requestIDHeader] = uuid.NewString()
	}
	return &logTrace
}

func getLogTrace(c *gin.Context) interface{} {
	if logTrace, ok := c.Get(contextKeyLogTrace); ok {
		return logTrace
	}
	return nil
}

func logResponse(c *gin.Context, responseBuffer *bytes.Buffer, startTime time.Time) {
	requestLog := getRequestLogBasic(c)
	if config.GetConfig().LOG_REQUEST_BODY_IN_RESPONSE {
		requestLog.Body, _ = c.Get(contextKeyRequestBody)
	}

	responseLog := commonentities.ResponseLog{
		StatusCode:   c.Writer.Status(),
		ResponseTime: time.Since(startTime).Milliseconds(),
		Data:         redactor.RedactSensitiveData(decodeJSONOrText(responseBuffer.Bytes())),
	}

	logger.Log.Info("Server Response",
		zap.Any("log_trace", getLogTrace(c)),
		zap.Any("request", requestLog),
		zap.Any("response", responseLog),
	)
}

// responseWriter copies everything written to the client, so the body can be logged.
type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *responseWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}
