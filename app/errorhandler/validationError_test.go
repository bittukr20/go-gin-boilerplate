package errorhandler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type address struct {
	City string `json:"city" binding:"required"`
}

type sampleRequest struct {
	Name    string   `json:"name"    binding:"required,min=3"`
	Code    string   `json:"code"    binding:"omitempty,oneof=A B"`
	Count   int      `json:"count"   binding:"omitempty,gte=1,lte=5"`
	Email   string   `json:"email"   binding:"omitempty,email"`
	Address *address `json:"address" binding:"required"`
}

func bindSample(requestBody string) *CustomError {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(requestBody))
	var request sampleRequest
	err := c.ShouldBindJSON(&request)
	if err == nil {
		return nil
	}
	return BuildValidationError(err)
}

func firstError(t *testing.T, requestBody string) ErrorObj {
	t.Helper()
	customErr := bindSample(requestBody)
	assert.NotNil(t, customErr)
	assert.Equal(t, http.StatusBadRequest, customErr.StatusCode)
	assert.NotEmpty(t, customErr.Errors)
	return customErr.Errors[0]
}

func TestBuildValidationError_AcceptsAValidBody(t *testing.T) {
	assert.Nil(t, bindSample(`{"name":"Ravi","address":{"city":"Pune"}}`))
}

func TestBuildValidationError_Messages(t *testing.T) {
	testCases := []struct {
		name     string
		body     string
		property string
		message  string
	}{
		{"required", `{"address":{"city":"Pune"}}`, "name", "name is required"},
		{"min", `{"name":"Ab","address":{"city":"Pune"}}`, "name", "name must have a minimum of 3 characters"},
		{"oneof", `{"name":"Ravi","code":"Z","address":{"city":"Pune"}}`, "code", "code must be one of: A, B"},
		{"gte", `{"name":"Ravi","count":-1,"address":{"city":"Pune"}}`, "count", "count must be greater than or equal to 1"},
		{"lte", `{"name":"Ravi","count":9,"address":{"city":"Pune"}}`, "count", "count must be less than or equal to 5"},
		{"email", `{"name":"Ravi","email":"x","address":{"city":"Pune"}}`, "email", "email must be a valid email address"},
		{"nested required", `{"name":"Ravi","address":{}}`, "address.city", "address.city is required"},
		{"missing object", `{"name":"Ravi"}`, "address", "address is required"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			first := firstError(t, testCase.body)
			assert.Equal(t, REQUEST_VALIDATION_ERROR, first.Code)
			assert.Equal(t, testCase.property, first.Property)
			assert.Equal(t, testCase.message, first.Message)
		})
	}
}

func TestBuildValidationError_WrongType(t *testing.T) {
	first := firstError(t, `{"name":"Ravi","count":"many","address":{"city":"Pune"}}`)

	assert.Equal(t, "count", first.Property)
	assert.Equal(t, "count must be of type integer but received string", first.Message)
}

func TestBuildValidationError_UnknownField(t *testing.T) {
	first := firstError(t, `{"name":"Ravi","nickname":"x","address":{"city":"Pune"}}`)

	assert.Equal(t, "nickname", first.Property)
	assert.Equal(t, "nickname is not allowed", first.Message)
}

func TestBuildValidationError_BrokenJSONAndEmptyBody(t *testing.T) {
	assert.Equal(t, "Invalid JSON syntax", firstError(t, `{"name":`).Message)
	assert.Equal(t, "Request body is required", firstError(t, ``).Message)
}
