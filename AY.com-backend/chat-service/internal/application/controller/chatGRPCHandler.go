package controller

import (
	"context"
	"errors"
	"time"

	"github.com/RyeT7/WEB-RU-242/chat-service/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/chat-service/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/chat-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/chat-service/pb/chat"
	"github.com/RyeT7/WEB-RU-242/chat-service/pb/media"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type ChatGRPCHandler struct {
	chatRepository repository.ChatRepository
	mediaClient    services.MediaServiceClient
	chat.UnimplementedChatServiceServer
}

func NewChatGRPCHandler(grpc *grpc.Server, chatRepository repository.ChatRepository, media services.MediaServiceClient) {
	gRPCHandler := &ChatGRPCHandler{
		chatRepository: chatRepository,
		mediaClient:    media,
	}

	chat.RegisterChatServiceServer(grpc, gRPCHandler)
}

func (h *ChatGRPCHandler) CreateChatroomPrivate(ctx context.Context, req *chat.CreateChatroomPrivateRequest) (*chat.CreateChatroomPrivateResponse, error) {
	if len(req.UserIds) <= 1 {
		return &chat.CreateChatroomPrivateResponse{}, status.Error(codes.InvalidArgument, "chatroom needs more than 1 users")
	}

	chatroomId := uuid.New()

	chatroom := entities.Chatroom{
		ChatroomID: chatroomId,
	}

	chatroomDetails := make([]entities.ChatroomDetail, 0)
	for _, user := range req.UserIds {
		userId, err := uuid.Parse(user)
		if err != nil {
			return &chat.CreateChatroomPrivateResponse{}, err
		}

		chatroomDetails = append(chatroomDetails, entities.ChatroomDetail{
			ChatroomID: chatroomId,
			UserID:     userId,
		})
	}

	cd, err := h.chatRepository.GetChatroomsByUsers(ctx, req.UserIds)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return &chat.CreateChatroomPrivateResponse{}, err
	}

	if len(cd) == 0 || cd == nil || errors.Is(err, gorm.ErrRecordNotFound) {
		err = h.chatRepository.CreateChatroom(ctx, chatroom, chatroomDetails)
		if err != nil {
			return &chat.CreateChatroomPrivateResponse{}, err
		}

		return &chat.CreateChatroomPrivateResponse{
			Status: true,
		}, nil
	}

	cdId := make([]string, 0)

	for _, room := range cd {
		cdId = append(cdId, room.ChatroomID.String())
	}

	ch, err := h.chatRepository.GetChatrooms(ctx, cdId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return &chat.CreateChatroomPrivateResponse{}, err
	}

	if len(ch) == 0 || errors.Is(err, gorm.ErrRecordNotFound) {
		err = h.chatRepository.CreateChatroom(ctx, chatroom, chatroomDetails)
		if err != nil {
			return &chat.CreateChatroomPrivateResponse{}, err
		}

		return &chat.CreateChatroomPrivateResponse{
			Status: true,
		}, nil
	}

	for _, room := range ch {
		if room.Type == "" {
			return &chat.CreateChatroomPrivateResponse{
				Status: false,
			}, nil
		}
	}

	err = h.chatRepository.CreateChatroom(ctx, chatroom, chatroomDetails)
	if err != nil {
		return &chat.CreateChatroomPrivateResponse{}, err
	}

	return &chat.CreateChatroomPrivateResponse{
		Status: true,
	}, nil
}

func (h *ChatGRPCHandler) CreateChatroomGroup(ctx context.Context, req *chat.CreateChatroomGroupRequest) (*chat.CreateChatroomGroupResponse, error) {
	if len(req.UserIds) <= 1 {
		return &chat.CreateChatroomGroupResponse{}, status.Error(codes.InvalidArgument, "chatroom needs more than 1 users")
	}

	chatroomId := uuid.New()

	mediaReq := media.UploadChatroomPictureRequest{
		ChatroomID:  chatroomId.String(),
		Media:       req.GroupPicture,
		ContentType: req.GroupPictureType,
	}

	temp, err := h.mediaClient.UploadChatroomPicture(ctx, &mediaReq)
	if err != nil {
		return &chat.CreateChatroomGroupResponse{}, err
	}

	chatroomPicture := temp.MediaURL

	chatroom := entities.Chatroom{
		ChatroomID:      chatroomId,
		ChatroomName:    req.Name,
		ChatroomPicture: chatroomPicture,
		Type:            "group",
	}

	chatroomDetails := make([]entities.ChatroomDetail, 0)
	for _, user := range req.UserIds {
		userId, err := uuid.Parse(user)
		if err != nil {
			return &chat.CreateChatroomGroupResponse{}, err
		}

		chatroomDetails = append(chatroomDetails, entities.ChatroomDetail{
			ChatroomID: chatroomId,
			UserID:     userId,
		})
	}

	err = h.chatRepository.CreateChatroom(ctx, chatroom, chatroomDetails)
	if err != nil {
		return &chat.CreateChatroomGroupResponse{}, err
	}

	return &chat.CreateChatroomGroupResponse{
		Status: true,
	}, nil
}

func (h *ChatGRPCHandler) GetChatroomsByUser(ctx context.Context, req *chat.GetChatroomsByUserRequest) (*chat.GetChatroomsByUserResponse, error) {
	chatroomDetails, err := h.chatRepository.GetChatroomsByUser(ctx, req.UserId)
	if err != nil {
		return &chat.GetChatroomsByUserResponse{}, err
	}

	chatrooms := make([]*chat.Chatroom, 0)

	for _, detail := range chatroomDetails {
		chatroom, err := h.chatRepository.GetChatroom(ctx, detail.ChatroomID.String())
		if err != nil {
			return &chat.GetChatroomsByUserResponse{}, err
		}

		chatroomName := ""
		chatroomPicture := ""
		if chatroom.Type == "" {
			cn, err := h.chatRepository.GetChatroomPrivateName(ctx, detail.ChatroomID.String(), detail.UserID.String())
			if err != nil {
				return &chat.GetChatroomsByUserResponse{}, err
			}

			chatroomName = cn.UserID.String()
			chatroomPicture = ""
		} else {
			chatroomName = chatroom.ChatroomName
			chatroomPicture = chatroom.ChatroomPicture
		}

		lastMessage, err := h.chatRepository.GetChatroomLastMessage(ctx, chatroom.ChatroomID.String())
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return &chat.GetChatroomsByUserResponse{}, err
		}

		if errors.Is(err, gorm.ErrRecordNotFound) || lastMessage == nil {
			chatrooms = append(chatrooms, &chat.Chatroom{
				ChatroomId:      chatroom.ChatroomID.String(),
				ChatroomName:    chatroomName,
				ChatroomPicture: chatroomPicture,
				Type:            chatroom.Type,
				LastMessage:     "",
				LastMessageTime: nil,
			})

			continue
		}

		if lastMessage.Message != "" {
			chatrooms = append(chatrooms, &chat.Chatroom{
				ChatroomId:      chatroom.ChatroomID.String(),
				ChatroomName:    chatroomName,
				ChatroomPicture: chatroomPicture,
				Type:            chatroom.Type,
				LastMessage:     lastMessage.Message,
				LastMessageTime: timestamppb.New(lastMessage.CreatedAt),
			})
		} else if lastMessage.Message == "" && lastMessage.Media != "" {
			chatrooms = append(chatrooms, &chat.Chatroom{
				ChatroomId:      chatroom.ChatroomID.String(),
				ChatroomName:    chatroomName,
				ChatroomPicture: chatroom.ChatroomPicture,
				Type:            chatroom.Type,
				LastMessage:     "Sent you a media item",
				LastMessageTime: timestamppb.New(lastMessage.CreatedAt),
			})
		}
	}

	return &chat.GetChatroomsByUserResponse{
		Status:    true,
		Chatrooms: chatrooms,
	}, nil
}

func (h *ChatGRPCHandler) GetChatroomHistory(ctx context.Context, req *chat.GetChatroomHistoryRequest) (*chat.GetChatroomHistoryResponse, error) {
	chatroom, err := h.chatRepository.GetChatroom(ctx, req.ChatroomId)
	if err != nil {
		return &chat.GetChatroomHistoryResponse{}, err
	}

	chatroomName := ""
	chatroomPicture := ""
	if chatroom.Type == "" {
		cn, err := h.chatRepository.GetChatroomPrivateName(ctx, chatroom.ChatroomID.String(), req.SenderId)
		if err != nil {
			return &chat.GetChatroomHistoryResponse{}, err
		}

		chatroomName = cn.UserID.String()
		chatroomPicture = ""
	} else {
		chatroomName = chatroom.ChatroomName
		chatroomPicture = chatroom.ChatroomPicture
	}

	messages, err := h.chatRepository.GetChatHistory(ctx, req.ChatroomId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return &chat.GetChatroomHistoryResponse{}, err
	}

	resp := make([]*chat.Message, 0)

	if len(messages) > 0 && !errors.Is(err, gorm.ErrRecordNotFound) {
		for _, message := range messages {
			resp = append(resp, &chat.Message{
				MessageId:      message.MessageID.String(),
				ChatroomId:     message.ChatroomID.String(),
				SenderId:       message.SenderID.String(),
				MessageContent: message.Message,
				Media:          message.Media,
				IsSender:       message.SenderID.String() == req.SenderId,
				CreatedAt:      timestamppb.New(message.CreatedAt),
			})
		}
	}

	return &chat.GetChatroomHistoryResponse{
		Status:          true,
		Messages:        resp,
		ChatroomId:      chatroom.ChatroomID.String(),
		ChatroomName:    chatroomName,
		ChatroomPicture: chatroomPicture,
		Type:            chatroom.Type,
	}, nil
}

func (h *ChatGRPCHandler) SendMessage(ctx context.Context, req *chat.SendMessageRequest) (*chat.SendMessageResponse, error) {
	messageId := uuid.New()

	chatroomId, err := uuid.Parse(req.ChatroomId)
	if err != nil {
		return &chat.SendMessageResponse{}, err
	}

	senderId, err := uuid.Parse(req.SenderId)
	if err != nil {
		return &chat.SendMessageResponse{}, err
	}

	mediaURL := ""
	if req.Media != nil {
		reqM := media.UploadChatMessageMediaRequest{
			ChatroomID:  req.ChatroomId,
			MessageID:   messageId.String(),
			Media:       req.Media.Media,
			ContentType: req.Media.Type,
		}

		temp, err := h.mediaClient.UploadChatMessageMedia(ctx, &reqM)
		if err != nil {
			return &chat.SendMessageResponse{}, err
		}

		mediaURL = temp.MediaURL
	}

	message := entities.Message{
		MessageID:  messageId,
		ChatroomID: chatroomId,
		SenderID:   senderId,
		Message:    req.MessageContent,
		Media:      mediaURL,
	}

	err = h.chatRepository.SendMessage(ctx, message)
	if err != nil {
		return &chat.SendMessageResponse{}, err
	}

	return &chat.SendMessageResponse{
		Status: true,
	}, nil
}

func (h *ChatGRPCHandler) AddMemberToGroup(ctx context.Context, req *chat.AddMemberToGroupRequest) (*chat.AddMemberToGroupResponse, error) {
	chatroom, err := h.chatRepository.GetChatroom(ctx, req.ChatroomId)
	if err != nil {
		return &chat.AddMemberToGroupResponse{
			Status:  false,
			Message: "Chatroom not found",
		}, nil
	}

	if chatroom.Type != "group" {
		return &chat.AddMemberToGroupResponse{
			Status:  false,
			Message: "Can only add members to group chats",
		}, nil
	}

	isInChatroom, err := h.chatRepository.IsUserInChatroom(ctx, req.ChatroomId, req.RequesterId)
	if err != nil {
		return &chat.AddMemberToGroupResponse{}, err
	}

	if !isInChatroom {
		return &chat.AddMemberToGroupResponse{
			Status:  false,
			Message: "You are not authorized to add members to this group",
		}, nil
	}

	err = h.chatRepository.AddMembersToGroup(ctx, req.ChatroomId, req.UserIds)
	if err != nil {
		return &chat.AddMemberToGroupResponse{
			Status:  false,
			Message: "Failed to add members to group",
		}, nil
	}

	return &chat.AddMemberToGroupResponse{
		Status:  true,
		Message: "Members added successfully",
	}, nil
}

func (h *ChatGRPCHandler) RemoveMemberFromGroup(ctx context.Context, req *chat.RemoveMemberFromGroupRequest) (*chat.RemoveMemberFromGroupResponse, error) {
	chatroom, err := h.chatRepository.GetChatroom(ctx, req.ChatroomId)
	if err != nil {
		return &chat.RemoveMemberFromGroupResponse{
			Status:  false,
			Message: "Chatroom not found",
		}, nil
	}

	if chatroom.Type != "group" {
		return &chat.RemoveMemberFromGroupResponse{
			Status:  false,
			Message: "Can only remove members from group chats",
		}, nil
	}

	isInChatroom, err := h.chatRepository.IsUserInChatroom(ctx, req.ChatroomId, req.RequesterId)
	if err != nil {
		return &chat.RemoveMemberFromGroupResponse{}, err
	}

	if !isInChatroom {
		return &chat.RemoveMemberFromGroupResponse{
			Status:  false,
			Message: "You are not authorized to remove members from this group",
		}, nil
	}

	err = h.chatRepository.RemoveMembersFromGroup(ctx, req.ChatroomId, req.UserIds)
	if err != nil {
		return &chat.RemoveMemberFromGroupResponse{
			Status:  false,
			Message: "Failed to remove members from group",
		}, nil
	}

	return &chat.RemoveMemberFromGroupResponse{
		Status:  true,
		Message: "Members removed successfully",
	}, nil
}

func (h *ChatGRPCHandler) UnsendMessage(ctx context.Context, req *chat.UnsendMessageRequest) (*chat.UnsendMessageResponse, error) {
	message, err := h.chatRepository.GetMessageById(ctx, req.MessageId)
	if err != nil {
		return &chat.UnsendMessageResponse{
			Status:  false,
			Message: "Message not found",
		}, nil
	}

	if message.SenderID.String() != req.SenderId {
		return &chat.UnsendMessageResponse{
			Status:  false,
			Message: "You can only unsend your own messages",
		}, nil
	}

	now := time.Now()
	timeDiff := now.Sub(message.CreatedAt)
	if timeDiff.Minutes() > 1 {
		return &chat.UnsendMessageResponse{
			Status:  false,
			Message: "Messages can only be unsent within 1 minute of sending",
		}, nil
	}

	err = h.chatRepository.UnsendMessage(ctx, req.MessageId)
	if err != nil {
		return &chat.UnsendMessageResponse{
			Status:  false,
			Message: "Failed to unsend message",
		}, nil
	}
	return &chat.UnsendMessageResponse{
		Status:  true,
		Message: "Message unsent successfully",
	}, nil
}

func (h *ChatGRPCHandler) GetChatroomMembers(ctx context.Context, req *chat.GetChatroomMembersRequest) (*chat.GetChatroomMembersResponse, error) {
	userIds, err := h.chatRepository.GetChatroomMembers(ctx, req.ChatroomId)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to get chatroom members")
	}

	return &chat.GetChatroomMembersResponse{
		UserIds: userIds,
	}, nil
}

func (h *ChatGRPCHandler) DeleteChatHistory(ctx context.Context, req *chat.DeleteChatHistoryRequest) (*chat.DeleteChatHistoryResponse, error) {
	err := h.chatRepository.DeleteChatHistoryForUser(ctx, req.ChatroomId, req.UserId)
	if err != nil {
		return &chat.DeleteChatHistoryResponse{
			Status:  false,
			Message: "Failed to delete chat history",
		}, status.Error(codes.Internal, "Failed to delete chat history")
	}

	return &chat.DeleteChatHistoryResponse{
		Status:  true,
		Message: "Chat history deleted successfully",
	}, nil
}
