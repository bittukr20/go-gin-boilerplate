package errorhandler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

const REQUEST_VALIDATION_ERROR = "REQUEST_VALIDATION_ERROR"
const unknownFieldPrefix = "json: unknown field "

func init() {
	// Unknown JSON fields are rejected, like additionalProperties: false in the Fastify boilerplate
	binding.EnableDecoderDisallowUnknownFields = true

	// Report the JSON field name (phone_number) instead of the Go field name (PhoneNumber)
	if engine, ok := binding.Validator.Engine().(*validator.Validate); ok {
		engine.RegisterTagNameFunc(getJSONFieldName)
	}
}

// getJSONFieldName uses the json tag (request bodies) and falls back to the form tag (query parameters).
func getJSONFieldName(field reflect.StructField) string {
	name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
	if name == "" {
		name = strings.SplitN(field.Tag.Get("form"), ",", 2)[0]
	}
	if name == "-" {
		return ""
	}
	return name
}

// getPropertyPath turns "CreateUserRequest.phone_number.country_code" into "phone_number.country_code".
func getPropertyPath(fe validator.FieldError) string {
	namespace := fe.Namespace()
	firstDot := strings.Index(namespace, ".")
	if firstDot == -1 {
		return namespace
	}
	return namespace[firstDot+1:]
}

func getValidationErrorMsg(fe validator.FieldError) string {
	property := getPropertyPath(fe)
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", property)
	case "min":
		return fmt.Sprintf("%s must have a minimum of %s %s", property, fe.Param(), getSizeUnit(fe))
	case "max":
		return fmt.Sprintf("%s must have a maximum of %s %s", property, fe.Param(), getSizeUnit(fe))
	case "len":
		return fmt.Sprintf("%s must have exactly %s %s", property, fe.Param(), getSizeUnit(fe))
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", property, fe.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", property, fe.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", property, fe.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", property, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", property, strings.ReplaceAll(fe.Param(), " ", ", "))
	case "email":
		return fmt.Sprintf("%s must be a valid email address", property)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", property)
	}
	return fmt.Sprintf("%s is invalid", property)
}

// getSizeUnit says what min, max and len count: characters for strings, items for lists, otherwise nothing.
func getSizeUnit(fe validator.FieldError) string {
	switch fe.Kind() {
	case reflect.String:
		return "characters"
	case reflect.Slice, reflect.Array, reflect.Map:
		return "items"
	}
	return "value"
}

func getUnmarshalTypeErrorMsg(ute *json.UnmarshalTypeError) string {
	expectedType := getTypeName(ute.Type)
	receivedValue := normalizeReceivedValue(ute.Value)
	return fmt.Sprintf("%s must be of type %s but received %s", getUnmarshalFieldName(ute), expectedType, receivedValue)
}

func getUnmarshalFieldName(ute *json.UnmarshalTypeError) string {
	if ute.Field != "" {
		return ute.Field
	}
	return ute.Struct
}

func normalizeReceivedValue(value string) string {
	value = strings.TrimSpace(value)

	if strings.HasPrefix(value, "number ") {
		numStr := strings.TrimPrefix(value, "number ")
		if strings.Contains(numStr, ".") {
			return "decimal number"
		}
		return "number"
	}
	return value
}

func getTypeName(t reflect.Type) string {
	if t == nil {
		return "unknown"
	}

	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "unsigned integer"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Bool:
		return "boolean"
	case reflect.String:
		return "string"
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Map, reflect.Struct:
		return "object"
	case reflect.Ptr:
		return getTypeName(t.Elem())
	default:
		return t.String()
	}
}

func newValidationError(errorObjs ...ErrorObj) *CustomError {
	return &CustomError{StatusCode: http.StatusBadRequest, Errors: errorObjs}
}

func newValidationErrorObj(property string, message string) ErrorObj {
	return ErrorObj{Code: REQUEST_VALIDATION_ERROR, Message: message, Property: property}
}

// BuildValidationError converts any request binding error into a 400 CustomError.
func BuildValidationError(err error) *CustomError {
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		errorObjs := make([]ErrorObj, len(validationErrors))
		for i, fe := range validationErrors {
			errorObjs[i] = newValidationErrorObj(getPropertyPath(fe), getValidationErrorMsg(fe))
		}
		return newValidationError(errorObjs...)
	}

	var typeError *json.UnmarshalTypeError
	if errors.As(err, &typeError) {
		return newValidationError(newValidationErrorObj(getUnmarshalFieldName(typeError), getUnmarshalTypeErrorMsg(typeError)))
	}

	var syntaxError *json.SyntaxError
	if errors.As(err, &syntaxError) || errors.Is(err, io.ErrUnexpectedEOF) {
		return newValidationError(newValidationErrorObj("", "Invalid JSON syntax"))
	}

	if errors.Is(err, io.EOF) {
		return newValidationError(newValidationErrorObj("", "Request body is required"))
	}

	if strings.HasPrefix(err.Error(), unknownFieldPrefix) {
		field := strings.Trim(strings.TrimPrefix(err.Error(), unknownFieldPrefix), `"`)
		return newValidationError(newValidationErrorObj(field, fmt.Sprintf("%s is not allowed", field)))
	}

	return newValidationError(newValidationErrorObj("", "Invalid request body"))
}

// HandleValidationErrors aborts the request with a 400 in the standard error format.
func HandleValidationErrors(c *gin.Context, err error) {
	customErr := BuildValidationError(err)
	c.AbortWithStatusJSON(customErr.StatusCode, gin.H{"errors": customErr.Errors})
}
