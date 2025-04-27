package repository

import (
	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	database *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		database: db,
	}
}

func (r *UserRepository) GetUserById(userId uuid.UUID) (*entities.User, error) {
	user := entities.User{
		UserID: userId,
	}

	result := r.database.First(&user)

	return &user, result.Error
}

func (r *UserRepository) CreateUser(user entities.User) error {
	result := r.database.Create(&user)

	return result.Error
}
