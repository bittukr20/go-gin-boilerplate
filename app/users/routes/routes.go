package userRoutes

import (
	appmiddlewares "github.com/bittukr20/go-gin-boilerplate/app/middlewares"
	"github.com/bittukr20/go-gin-boilerplate/app/users/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/users/handlers"

	"github.com/gin-gonic/gin"
)

func InitializeRoutes(router *gin.Engine) {
	h := handlers.InitUserHandler()
	router.POST("/v1/users",
		appmiddlewares.ParseAndValidateRequest(entities.CreateUserRequest{}),
		h.CreateUser)
}
