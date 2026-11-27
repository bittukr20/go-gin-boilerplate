package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"
	appmiddlewares "github.com/bittukr20/go-gin-boilerplate/app/middlewares"
	"github.com/bittukr20/go-gin-boilerplate/app/users/entities"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type fakeUserService struct {
	response *entities.CreateUserResponse
	err      *errorhandler.CustomError
}

func (f *fakeUserService) CreateUser(
	_ *commonentities.LogTrace, _ *entities.CreateUserRequest,
) (*entities.CreateUserResponse, *errorhandler.CustomError) {
	return f.response, f.err
}

func sendCreateUserRequest(service userCreator, requestBody string) *httptest.ResponseRecorder {
	logger.Log = zap.NewNop()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(appmiddlewares.RequestLogger(), errorhandler.CustomErrorHandler())
	router.POST("/v1/users",
		appmiddlewares.ParseAndValidateRequest(entities.CreateUserRequest{}),
		NewUserHandler(service).CreateUser)

	request := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBufferString(requestBody))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

const validBody = `{"full_name":"Ravi Kumar Singh","phone_number":{"country_code":"+91","number":"9876543210"}}`

func TestCreateUserHandler_Returns201WithTheUserID(t *testing.T) {
	service := &fakeUserService{response: &entities.CreateUserResponse{UserID: "abc"}}

	recorder := sendCreateUserRequest(service, validBody)

	assert.Equal(t, http.StatusCreated, recorder.Code)
	assert.JSONEq(t, `{"user_id":"abc"}`, recorder.Body.String())
}

func TestCreateUserHandler_ReturnsTheServiceError(t *testing.T) {
	service := &fakeUserService{err: errorhandler.CreateNotFoundError("missing")}

	recorder := sendCreateUserRequest(service, validBody)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.JSONEq(t, `{"errors":[{"code":"NOT_FOUND","message":"missing","property":""}]}`, recorder.Body.String())
}

func TestCreateUserHandler_Returns400AndSkipsTheServiceForAnInvalidBody(t *testing.T) {
	service := &fakeUserService{response: &entities.CreateUserResponse{UserID: "abc"}}

	recorder := sendCreateUserRequest(service, `{"full_name":"short"}`)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "REQUEST_VALIDATION_ERROR")
}
