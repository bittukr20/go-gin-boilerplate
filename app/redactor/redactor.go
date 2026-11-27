// Package redactor hides secrets before data is logged.
package redactor

import "strings"

const REDACTED_VALUE = "****"

var sensitiveKeys = map[string]struct{}{
	"password":         {},
	"new_password":     {},
	"newpassword":      {},
	"current_password": {},
	"currentpassword":  {},
	"confirm_password": {},
	"confirmpassword":  {},
	"otp":              {},
	"pin":              {},
	"token":            {},
	"access_token":     {},
	"accesstoken":      {},
	"refresh_token":    {},
	"refreshtoken":     {},
	"id_token":         {},
	"secret":           {},
	"client_secret":    {},
	"api_key":          {},
	"apikey":           {},
	"x-api-key":        {},
	"authorization":    {},
	"cookie":           {},
	"set-cookie":       {},
}

func isSensitiveKey(key string) bool {
	_, found := sensitiveKeys[strings.ToLower(key)]
	return found
}

// RedactSensitiveData returns a copy of data where the value of every sensitive key
// (password, otp, token, authorization, ...) is replaced by "****", at any depth.
// The input is never changed. It understands decoded JSON (map[string]interface{} and
// []interface{}) and header or query maps (map[string][]string). Other values are returned as they are.
func RedactSensitiveData(data interface{}) interface{} {
	switch value := data.(type) {
	case map[string]interface{}:
		return redactObject(value)
	case []interface{}:
		return redactArray(value)
	case map[string][]string:
		return redactStringListMap(value)
	}
	return data
}

func redactObject(object map[string]interface{}) map[string]interface{} {
	redacted := make(map[string]interface{}, len(object))
	for key, value := range object {
		if isSensitiveKey(key) {
			redacted[key] = REDACTED_VALUE
			continue
		}
		redacted[key] = RedactSensitiveData(value)
	}
	return redacted
}

func redactArray(array []interface{}) []interface{} {
	redacted := make([]interface{}, len(array))
	for i, item := range array {
		redacted[i] = RedactSensitiveData(item)
	}
	return redacted
}

func redactStringListMap(stringListMap map[string][]string) map[string]interface{} {
	redacted := make(map[string]interface{}, len(stringListMap))
	for key, values := range stringListMap {
		if isSensitiveKey(key) {
			redacted[key] = REDACTED_VALUE
			continue
		}
		redacted[key] = values
	}
	return redacted
}
