package appmiddlewares

import (
	"reflect"

	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"

	"github.com/gin-gonic/gin"
)

// Middleware to parse and validate the request body
func ParseAndValidateRequest[T any](dto T) gin.HandlerFunc {
	dtoType := reflect.TypeOf(dto)
	return func(c *gin.Context) {
		// Create a new instance of the DTO type
		dtoPtr := reflect.New(dtoType).Interface()

		// Bind JSON to the new instance
		if err := c.ShouldBindJSON(dtoPtr); err != nil {
			// Handle validation errors using errorhandler
			errorhandler.HandleValidationErrors(c, err)
			// Abort the request
			c.Abort()
			return
		}

		// Forward the parsed body to the route handler
		c.Set("parsedBody", dtoPtr)
		c.Next()
	}
}

// ParseAndValidateQuery validates the query parameters of a GET request against the DTO.
// Tag the fields with form (and json): `form:"user_id" json:"user_id" binding:"required,uuid"`.
func ParseAndValidateQuery[T any](dto T) gin.HandlerFunc {
	dtoType := reflect.TypeOf(dto)
	return func(c *gin.Context) {
		dtoPtr := reflect.New(dtoType).Interface()

		if err := c.ShouldBindQuery(dtoPtr); err != nil {
			errorhandler.HandleValidationErrors(c, err)
			c.Abort()
			return
		}

		c.Set("parsedQuery", dtoPtr)
		c.Next()
	}
}
