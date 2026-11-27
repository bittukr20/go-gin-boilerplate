package errorhandler

import "strings"

type ErrorObj struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Property string `json:"property"`
}

type InputErrorObj struct {
	HttpCode int
	Code     string
	Message  string
	Property string
}

type CustomError struct {
	StatusCode int        `json:"status_code"`
	Errors     []ErrorObj `json:"errors"`
}

func (e *CustomError) Error() string {
	// Implement the logic to format the error message as a string here
	// For example, you could concatenate all error messages
	var errorMsgs []string
	for _, err := range e.Errors {
		errorMsgs = append(errorMsgs, err.Message)
	}
	return strings.Join(errorMsgs, ", ")
}

func Create(input *InputErrorObj) *CustomError {

	errors := make([]ErrorObj, 0)

	errors = append(errors, ErrorObj{
		Code:     input.Code,
		Message:  input.Message,
		Property: input.Property,
	})
	return &CustomError{
		StatusCode: input.HttpCode,
		Errors:     errors,
	}
}

func CreateInternalServerError(message string) *CustomError {
	errors := make([]ErrorObj, 0)
	errors = append(errors, ErrorObj{
		Code:     "INTERNAL_SERVER_ERROR",
		Message:  message,
		Property: "",
	})
	return &CustomError{
		StatusCode: 500,
		Errors:     errors,
	}
}

func CreateNotFoundError(message string) *CustomError {
	errors := make([]ErrorObj, 0)
	errors = append(errors, ErrorObj{
		Code:     "NOT_FOUND",
		Message:  message,
		Property: "",
	})
	return &CustomError{
		StatusCode: 404,
		Errors:     errors,
	}
}

func CreateBadRequestError(message string, property string) *CustomError {
	errors := make([]ErrorObj, 0)
	errors = append(errors, ErrorObj{
		Code:     "BAD_REQUEST",
		Message:  message,
		Property: property,
	})
	return &CustomError{
		StatusCode: 400,
		Errors:     errors,
	}
}

func CreatePreconditionFailedError(message string, property string) *CustomError {
	errors := make([]ErrorObj, 0)
	errors = append(errors, ErrorObj{
		Code:     "PRECONDITION_FAILED",
		Message:  message,
		Property: property,
	})
	return &CustomError{
		StatusCode: 412,
		Errors:     errors,
	}
}
