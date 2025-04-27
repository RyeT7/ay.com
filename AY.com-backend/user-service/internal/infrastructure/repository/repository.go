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

func (r *UserRepository) GetUserById(userId uuid.UUID) *entities.User {
	user := entities.User{
		UserID: userId,
	}

	r.database.First(&user)

	return &user
}
