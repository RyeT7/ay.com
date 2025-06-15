package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	Database *gorm.DB
	redis    *redis.Client
}

func NewUserRepository(db *gorm.DB, redis *redis.Client) *UserRepository {
	return &UserRepository{
		Database: db,
		redis:    redis,
	}
}

func (r *UserRepository) GetUserById(userId uuid.UUID) (*entities.User, error) {
	ctx := context.Background()
	key := fmt.Sprintf("user:%s", userId.String())

	redUser, err := r.redis.Get(ctx, key).Result()

	if err == nil {
		var user entities.User
		err = json.Unmarshal([]byte(redUser), &user)
		if err == nil {
			log.Print("User retrieved from redis cache")
			return &user, nil
		}
	}

	var user entities.User
	result := r.Database.Where("user_id = ?", userId).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	data, err := json.Marshal(user)
	if err != nil {
		return nil, err
	}

	redisErr := r.redis.Set(ctx, key, data, time.Hour)
	if redisErr.Err() != nil {
		log.Output(3, redisErr.Err().Error())
	}

	return &user, nil
}

func (r *UserRepository) CreateUser(user entities.User) error {
	result := r.Database.Create(&user)

	if result.Error != nil {
		return result.Error
	}

	ctx := context.Background()
	key := fmt.Sprintf("user:%s", user.UserID.String())

	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return r.redis.Set(ctx, key, data, time.Hour).Err()
}

func (r *UserRepository) GetUserByEmail(email string) (*entities.User, error) {
	var user entities.User

	result := r.Database.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) GetUsers(
	includeNotAllowedUserIds bool,
	notAllowedUserIds []string,
	bySearch bool,
	query string,
	byProvidedIds bool,
	userIds []string,
	hasLimit bool,
	limit int,
	byPage bool,
	page int,
	orderDescBy string,
	orderAscBy string,
	includeUser bool,
	userId string,
) ([]entities.User, error) {
	var users []entities.User

	tx := r.Database.Model(&entities.User{})

	if includeNotAllowedUserIds && len(notAllowedUserIds) > 0 {
		tx = tx.Where("user_id NOT in ?", notAllowedUserIds)
	}

	if bySearch {
		tx = tx.Where(`EXISTS (SELECT 1 FROM REGEXP_SPLIT_TO_TABLE(LOWER(name), '\s+') AS token, REGEXP_SPLIT_TO_TABLE(LOWER(?), '\s+') AS token_title WHERE damerau_levenshtein(LOWER(token_title), token) < ?)`, query, 5)
	}

	if byProvidedIds && len(userIds) > 0 {
		tx = tx.Where("user_id IN ?", userIds)
	}

	if byPage {
		tx = tx.Offset(limit * (page - 1))
	}

	if hasLimit {
		tx = tx.Limit(limit)
	}

	if !includeUser {
		tx = tx.Where("user_id != ?", userId)
	}

	if orderDescBy != "" {
		tx = tx.Order(clause.OrderByColumn{
			Column: clause.Column{Name: orderDescBy},
			Desc:   true,
		})
	}

	if orderAscBy != "" {
		tx = tx.Order(clause.OrderByColumn{
			Column: clause.Column{Name: orderAscBy},
			Desc:   false,
		})
	}

	tx = tx.Order("created_at DESC")

	err := tx.Find(&users).Error
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) GetUserByUsername(username string) (*entities.User, error) {
	var user entities.User

	result := r.Database.Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) GetUserByGoogleID(googleId string) (*entities.User, error) {
	var user entities.User

	result := r.Database.Where("google_id = ?", googleId).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "user not found")
	} else if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) GetSecurityQuestions() (*[]entities.SecurityQuestions, error) {
	var questions []entities.SecurityQuestions

	result := r.Database.Find(&questions)
	if result.Error != nil {
		return nil, result.Error
	}

	return &questions, nil
}

func (r *UserRepository) GetSecurityByQuestion(question string) (*int, error) {
	var questions []entities.SecurityQuestions

	result := r.Database.Where("question_content = ?", question).Find(&questions)
	if result.Error != nil {
		return nil, result.Error
	}

	if len(questions) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	return &questions[0].QuestionID, nil
}

func (r *UserRepository) AddUserSecurity(userId uuid.UUID, questionID int, answer string) error {
	userSecurity := entities.UserSecurity{
		UserID:     userId,
		QuestionID: questionID,
		Answer:     answer,
	}

	result := r.Database.Create(&userSecurity)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *UserRepository) UpdateUser(userId uuid.UUID, updated entities.User) error {
	result := r.Database.Model(&entities.User{}).Where("user_id = ?", userId).Updates(updated)
	if result.Error != nil {
		return result.Error
	}

	var user entities.User
	if err := r.Database.First(&user, "user_id = ?", userId).Error; err != nil {
		return err
	}

	ctx := context.Background()
	key := fmt.Sprintf("user:%s", user.UserID.String())

	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return r.redis.Set(ctx, key, data, time.Hour).Err()
}

func (r *UserRepository) UpdateUserJson(userId string) error {
	var userData entities.User
	err := r.Database.Where("user_id = ?", userId).First(&userData).Error
	if err != nil {
		return err
	}

	ctx := context.Background()
	key := fmt.Sprintf("user:%s", userData.UserID.String())

	data, err := json.Marshal(userData)
	if err != nil {
		return err
	}

	return r.redis.Set(ctx, key, data, time.Hour).Err()
}

func (r *UserRepository) FollowUser(userId string, followingId string) error {
	tx := r.Database.Begin()

	err := tx.Model(&entities.User{}).Where("user_id = ?", userId).Update("following_count", gorm.Expr("following_count + 1")).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Model(&entities.User{}).Where("user_id = ?", followingId).Update("followers_count", gorm.Expr("followers_count + 1")).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	err = r.UpdateUserJson(userId)
	if err != nil {
		return err
	}

	err = r.UpdateUserJson(followingId)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) UnfollowUser(userId string, followingId string) error {
	tx := r.Database.Begin()

	err := tx.Model(&entities.User{}).Where("user_id = ?", userId).Update("following_count", gorm.Expr("following_count - 1")).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Model(&entities.User{}).Where("user_id = ?", followingId).Update("followers_count", gorm.Expr("followers_count - 1")).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	err = r.UpdateUserJson(userId)
	if err != nil {
		return err
	}

	err = r.UpdateUserJson(followingId)
	if err != nil {
		return err
	}

	return nil
}
