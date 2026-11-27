package handlers

import (
	"net/http"

	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	"github.com/bittukr20/go-gin-boilerplate/app/typeParser"
	"github.com/bittukr20/go-gin-boilerplate/app/users/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/users/services"

	"github.com/gin-gonic/gin"
)

// userCreator is the part of the service the handler needs. Tests replace it with a fake.
type userCreator interface {
	CreateUser(
		logTrace *commonentities.LogTrace, request *entities.CreateUserRequest,
	) (*entities.CreateUserResponse, *errorhandler.CustomError)
}

type UserHandler struct {
	userService userCreator
}

func InitUserHandler() *UserHandler {
	return NewUserHandler(services.InitUserService())
}

func NewUserHandler(userService userCreator) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	logTrace, request, ok := typeParser.GetContextData[entities.CreateUserRequest](c)
	if !ok {
		return
	}
	response, err := h.userService.CreateUser(logTrace, request)
	if err != nil {
		c.Error(err)
		return
	}
	c.IndentedJSON(http.StatusCreated, response)
}
