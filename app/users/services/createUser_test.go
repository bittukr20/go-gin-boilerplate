package services

import (
	"encoding/json"
	"net/http"
	"testing"

	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	"github.com/bittukr20/go-gin-boilerplate/app/users/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/users/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeUserRepository struct {
	createdUser *models.User
	returnError *errorhandler.CustomError
	savedUserID uuid.UUID
}

func (f *fakeUserRepository) Create(
	_ *commonentities.LogTrace, user *models.User,
) (*models.User, *errorhandler.CustomError) {
	f.createdUser = user
	if f.returnError != nil {
		return nil, f.returnError
	}
	user.ID = f.savedUserID
	return user, nil
}

func buildRequest() *entities.CreateUserRequest {
	return &entities.CreateUserRequest{
		FullName:    "Ravi Kumar Singh",
		PhoneNumber: &entities.PhoneNumber{CountryCode: "+91", Number: "9876543210"},
	}
}

func TestCreateUser_ReturnsTheNewUserID(t *testing.T) {
	userID := uuid.New()
	fakeRepo := &fakeUserRepository{savedUserID: userID}
	service := NewUserService(fakeRepo)

	response, err := service.CreateUser(&commonentities.LogTrace{}, buildRequest())

	require.Nil(t, err)
	assert.Equal(t, userID.String(), response.UserID)
}

func TestCreateUser_SavesNameAndPhoneNumberAsJSON(t *testing.T) {
	fakeRepo := &fakeUserRepository{savedUserID: uuid.New()}
	service := NewUserService(fakeRepo)

	_, err := service.CreateUser(&commonentities.LogTrace{}, buildRequest())

	require.Nil(t, err)
	assert.Equal(t, "Ravi Kumar Singh", fakeRepo.createdUser.FullName)
	var savedPhoneNumber entities.PhoneNumber
	require.NoError(t, json.Unmarshal([]byte(fakeRepo.createdUser.PhoneNumber), &savedPhoneNumber))
	assert.Equal(t, entities.PhoneNumber{CountryCode: "+91", Number: "9876543210"}, savedPhoneNumber)
}

func TestCreateUser_ReturnsTheRepositoryError(t *testing.T) {
	duplicateError := errorhandler.Create(&errorhandler.InputErrorObj{
		HttpCode: http.StatusConflict, Code: "UNIQUE_KEY_VIOLATION", Message: "duplicate", Property: "full_name",
	})
	service := NewUserService(&fakeUserRepository{returnError: duplicateError})

	response, err := service.CreateUser(&commonentities.LogTrace{}, buildRequest())

	assert.Nil(t, response)
	assert.Equal(t, duplicateError, err)
}
