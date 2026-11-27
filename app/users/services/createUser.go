package services

import (
	"encoding/json"

	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	"github.com/bittukr20/go-gin-boilerplate/app/users/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/users/models"
	"github.com/bittukr20/go-gin-boilerplate/app/users/repository"
)

// userCreator is the part of the repository the service needs. Tests replace it with a fake.
type userCreator interface {
	Create(logTrace *commonentities.LogTrace, user *models.User) (*models.User, *errorhandler.CustomError)
}

type UserService struct {
	userRepo userCreator
}

func InitUserService() *UserService {
	return NewUserService(repository.InitUserRepository())
}

func NewUserService(userRepo userCreator) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) CreateUser(
	logTrace *commonentities.LogTrace, request *entities.CreateUserRequest,
) (*entities.CreateUserResponse, *errorhandler.CustomError) {
	phoneNumber, err := json.Marshal(request.PhoneNumber)
	if err != nil {
		return nil, errorhandler.CreateInternalServerError("Failed to encode phone number")
	}

	user, customErr := s.userRepo.Create(logTrace, &models.User{
		FullName:    request.FullName,
		PhoneNumber: string(phoneNumber),
	})
	if customErr != nil {
		return nil, customErr
	}
	return &entities.CreateUserResponse{UserID: user.ID.String()}, nil
}
