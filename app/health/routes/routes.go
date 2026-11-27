package healthRoutes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitializeRoutes(router *gin.Engine) {

	// healt api
	router.GET("/health", func(c *gin.Context) {
		c.IndentedJSON(http.StatusOK, "I'm alive")
	})
}
