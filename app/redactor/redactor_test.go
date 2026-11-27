package redactor

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func decode(t *testing.T, text string) interface{} {
	t.Helper()
	var value interface{}
	assert.NoError(t, json.Unmarshal([]byte(text), &value))
	return value
}

func TestRedactSensitiveData_HidesSecretsAtAnyDepth(t *testing.T) {
	input := decode(t, `{"name":"Ravi","Password":"p1","user":{"otp":"123456","tags":[{"token":"t1","ok":1}]}}`)

	redacted := RedactSensitiveData(input)

	assert.Equal(t, decode(t, `{"name":"Ravi","Password":"****","user":{"otp":"****","tags":[{"token":"****","ok":1}]}}`), redacted)
}

func TestRedactSensitiveData_DoesNotChangeTheInput(t *testing.T) {
	input := decode(t, `{"password":"p1"}`)

	RedactSensitiveData(input)

	assert.Equal(t, decode(t, `{"password":"p1"}`), input)
}

func TestRedactSensitiveData_HidesSensitiveHeadersAndQueryValues(t *testing.T) {
	headers := map[string][]string{"Authorization": {"Bearer abc"}, "X-Request-Id": {"r1"}, "Cookie": {"s=1"}}

	redacted := RedactSensitiveData(headers).(map[string]interface{})

	assert.Equal(t, REDACTED_VALUE, redacted["Authorization"])
	assert.Equal(t, REDACTED_VALUE, redacted["Cookie"])
	assert.Equal(t, []string{"r1"}, redacted["X-Request-Id"])
}

func TestRedactSensitiveData_ReturnsOtherValuesUnchanged(t *testing.T) {
	assert.Equal(t, "text", RedactSensitiveData("text"))
	assert.Nil(t, RedactSensitiveData(nil))
}
