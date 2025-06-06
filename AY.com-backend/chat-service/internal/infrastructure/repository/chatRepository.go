package repository

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/chat-service/internal/domain/entities"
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

	err := tx.Create(chatroom).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Create(chatroomDetails).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *ChatRepository) GetChatroomsByUser(ctx context.Context, userId string) ([]entities.ChatroomDetail, error) {
	var chatrooms []entities.ChatroomDetail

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
	var messages []entities.Message

	err := r.Database.Where("chatroom_id = ?", chatroomid).Order("created_at DESC").First(&messages).Error
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *ChatRepository) SendMessage(ctx context.Context, message entities.Message) error {
	return r.Database.Create(message).Error
}
