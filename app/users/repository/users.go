package repository

import (
	"errors"

	"github.com/bittukr20/go-gin-boilerplate/app/db"
	commonentities "github.com/bittukr20/go-gin-boilerplate/app/entities"
	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"
	"github.com/bittukr20/go-gin-boilerplate/app/users/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserRepository struct{ db *gorm.DB }

func InitUserRepository() *UserRepository {
	return &UserRepository{db: db.GetAppDB()}
}

func (r *UserRepository) Create(
	logTrace *commonentities.LogTrace, user *models.User,
) (*models.User, *errorhandler.CustomError) {
	res := r.db.Create(user)
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
			return nil, errorhandler.Create(&errorhandler.InputErrorObj{
				HttpCode: 409,
				Code:     "UNIQUE_KEY_VIOLATION",
				Message:  "A user with this full_name already exists",
				Property: "full_name",
			})
		}
		logger.Log.Error("Failed to create user",
			zap.Any("error", res.Error),
			zap.Any("log_trace", logTrace))
		return nil, errorhandler.CreateInternalServerError("Failed to create user")
	}
	return user, nil
}
