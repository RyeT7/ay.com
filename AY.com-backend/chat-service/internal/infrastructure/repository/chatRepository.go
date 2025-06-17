package repository

import (
	"context"
	"log"

	"github.com/RyeT7/WEB-RU-242/chat-service/internal/domain/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChatRepository struct {
	Database *gorm.DB
}

func NewChatRepository(db *gorm.DB) *ChatRepository {
	return &ChatRepository{
		Database: db,
	}
}

func (r *ChatRepository) CreateChatroom(ctx context.Context, chatroom entities.Chatroom, chatroomDetails []entities.ChatroomDetail) error {
	tx := r.Database.WithContext(ctx).Begin()

	err := tx.Create(&chatroom).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Create(&chatroomDetails).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *ChatRepository) GetChatroomsByUsers(ctx context.Context, userIds []string) ([]entities.ChatroomDetail, error) {
	chatrooms := make([]entities.ChatroomDetail, 0)

	subquery := r.Database.Model(&entities.ChatroomDetail{}).Select("chatroom_id").Where("user_id IN ?", userIds).Group("chatroom_id").Having("COUNT(DISTINCT user_id) = ?", len(userIds))

	err := r.Database.Where("chatroom_id IN (?)", subquery).Find(&chatrooms).Error
	if err != nil {
		return nil, err
	}

	log.Print(chatrooms)

	return chatrooms, nil
}

func (r *ChatRepository) GetChatrooms(ctx context.Context, chatroomIds []string) ([]entities.Chatroom, error) {
	chatrooms := make([]entities.Chatroom, 0)

	if len(chatroomIds) == 0 {
		return chatrooms, nil
	}

	err := r.Database.Where("chatroom_id IN ?", chatroomIds).Find(&chatrooms).Error
	if err != nil {
		return nil, err
	}

	return chatrooms, nil
}

func (r *ChatRepository) GetChatroomsByUser(ctx context.Context, userId string) ([]entities.ChatroomDetail, error) {
	chatrooms := make([]entities.ChatroomDetail, 0)

	err := r.Database.Where("user_id = ?", userId).Where("deleted_for_me = false").Find(&chatrooms).Error
	if err != nil {
		return nil, err
	}

	return chatrooms, nil
}

func (r *ChatRepository) GetChatroom(ctx context.Context, chatroomid string) (*entities.Chatroom, error) {
	var chatroom entities.Chatroom

	err := r.Database.Where("chatroom_id = ?", chatroomid).First(&chatroom).Error
	if err != nil {
		return nil, err
	}

	return &chatroom, nil
}

func (r *ChatRepository) GetChatroomPrivateName(ctx context.Context, chatroomId string, userId string) (*entities.ChatroomDetail, error) {
	var chatroom entities.ChatroomDetail

	err := r.Database.Where("chatroom_id = ? AND user_id != ?", chatroomId, userId).First(&chatroom).Error
	if err != nil {
		return nil, err
	}

	return &chatroom, nil
}

func (r *ChatRepository) GetChatroomDetail(ctx context.Context, chatroomid string) ([]entities.ChatroomDetail, error) {
	var chatroomDetails []entities.ChatroomDetail

	err := r.Database.Where("chatroom_id = ?", chatroomid).Find(&chatroomDetails).Error
	if err != nil {
		return nil, err
	}

	return chatroomDetails, nil
}

func (r *ChatRepository) GetChatroomLastMessage(ctx context.Context, chatroomid string) (*entities.Message, error) {
	var message entities.Message

	err := r.Database.Where("chatroom_id = ?", chatroomid).Order("created_at DESC").First(&message).Error
	if err != nil {
		return nil, err
	}

	return &message, nil
}

func (r *ChatRepository) GetChatHistory(ctx context.Context, chatroomid string) ([]entities.Message, error) {
	messages := make([]entities.Message, 0)

	err := r.Database.Where("chatroom_id = ?", chatroomid).Order("created_at ASC").Find(&messages).Error
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *ChatRepository) SendMessage(ctx context.Context, message entities.Message) error {
	return r.Database.Create(&message).Error
}

func (r *ChatRepository) AddMembersToGroup(ctx context.Context, chatroomId string, userIds []string) error {
	tx := r.Database.WithContext(ctx).Begin()

	for _, userId := range userIds {
		var existingDetail entities.ChatroomDetail
		err := tx.Unscoped().Where("chatroom_id = ? AND user_id = ?", chatroomId, userId).First(&existingDetail).Error

		if err == gorm.ErrRecordNotFound {
			newDetail := entities.ChatroomDetail{
				ChatroomID: uuid.MustParse(chatroomId),
				UserID:     uuid.MustParse(userId),
			}
			err = tx.Create(&newDetail).Error
			if err != nil {
				tx.Rollback()
				return err
			}
		} else if err != nil {
			tx.Rollback()
			return err
		} else {
			err = tx.Unscoped().Model(&existingDetail).Update("deleted_at", nil).Error
			if err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	return tx.Commit().Error
}

func (r *ChatRepository) RemoveMembersFromGroup(ctx context.Context, chatroomId string, userIds []string) error {
	return r.Database.WithContext(ctx).
		Where("chatroom_id = ? AND user_id IN ?", chatroomId, userIds).
		Delete(&entities.ChatroomDetail{}).Error
}

func (r *ChatRepository) GetMessageById(ctx context.Context, messageId string) (*entities.Message, error) {
	var message entities.Message

	err := r.Database.Where("message_id = ?", messageId).First(&message).Error
	if err != nil {
		return nil, err
	}

	return &message, nil
}

func (r *ChatRepository) UnsendMessage(ctx context.Context, messageId string) error {
	return r.Database.Where("message_id = ?", messageId).Delete(&entities.Message{}).Error
}

func (r *ChatRepository) IsUserInChatroom(ctx context.Context, chatroomId string, userId string) (bool, error) {
	var count int64
	err := r.Database.Model(&entities.ChatroomDetail{}).
		Where("chatroom_id = ? AND user_id = ? AND deleted_for_me = false", chatroomId, userId).
		Count(&count).Error

	return count > 0, err
}

func (r *ChatRepository) GetChatroomType(ctx context.Context, chatroomId string) (string, error) {
	var chatroom entities.Chatroom

	err := r.Database.WithContext(ctx).
		Where("chatroom_id = ?", chatroomId).
		First(&chatroom).Error

	if err != nil {
		return "", err
	}

	return chatroom.Type, nil
}

func (r *ChatRepository) IsUserChatroomAdmin(ctx context.Context, chatroomId string, userId string) (bool, error) {
	var count int64

	err := r.Database.WithContext(ctx).
		Model(&entities.Chatroom{}).
		Where("chatroom_id = ? AND created_by = ?", chatroomId, userId).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *ChatRepository) GetChatroomMembers(ctx context.Context, chatroomId string) ([]string, error) {
	var chatroomDetails []entities.ChatroomDetail

	err := r.Database.WithContext(ctx).
		Where("chatroom_id = ?", chatroomId).
		Find(&chatroomDetails).Error

	if err != nil {
		return nil, err
	}

	userIds := make([]string, 0, len(chatroomDetails))
	for _, detail := range chatroomDetails {
		userIds = append(userIds, detail.UserID.String())
	}

	return userIds, nil
}

func (r *ChatRepository) DeleteChatHistoryForUser(ctx context.Context, chatroomId string, userId string) error {
	err := r.Database.WithContext(ctx).Model(&entities.ChatroomDetail{}).
		Where("chatroom_id = ? AND user_id = ?", chatroomId, userId).
		Update("deleted_for_me", true).Error

	if err != nil {
		return err
	}

	return nil
}
