package entities

import (
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GetChatroomsByUserRequest struct {
	UserId string `json:"userId"`
}

type GetChatroomsByUserResponse struct {
	Chatrooms []Chatroom `json:"chatrooms"`
}

type Chatroom struct {
	ChatroomId      string                 `json:"chatroomId"`
	ChatroomName    string                 `json:"chatroomName"`
	ChatroomHandler string                 `json:"chatroomHandler"`
	ChatroomPicture string                 `json:"chatroomPicture"`
	Type            string                 `json:"type"`
	LastMessage     string                 `json:"lastMessage"`
	LastMessageTime *timestamppb.Timestamp `json:"lastMessageTime"`
}

type Message struct {
	MessageId     string                 `json:"messageId"`
	ChatroomId    string                 `json:"chatroomId"`
	SenderPicture string                 `json:"senderPicture"`
	SenderName    string                 `json:"senderName"`
	Message       string                 `json:"message"`
	Media         string                 `json:"media"`
	IsSender      bool                   `json:"isSender"`
	CreatedAt     *timestamppb.Timestamp `json:"createdAt"`
}

type ChatroomHistory struct {
	ChatroomId      string    `json:"chatroomId"`
	ChatroomName    string    `json:"chatroomName"`
	ChatroomHandler string    `json:"chatroomHandler"`
	ChatroomPicture string    `json:"chatroomPicture"`
	Type            string    `json:"type"`
	Messages        []Message `json:"messages"`
}

type GetChatroomHistoryRequest struct {
	ChatroomId string `json:"chatroomId"`
	SenderId   string `json:"senderId"`
}

type ChatMedia struct {
	Media     []byte `json:"media" binding:"required"`
	MediaType string `json:"mediaType" binding:"required"`
}

type SendMessageRequest struct {
	ChatroomId string     `json:"chatroomId"`
	Message    string     `json:"message"`
	Media      *ChatMedia `json:"media,omitempty"`
}

type CreateChatroomPrivateRequest struct {
	WithUser string `json:"withUser"`
}

type CreateChatroomGroupRequest struct {
	WithUsers        []string `json:"withUsers"`
	Name             string   `json:"name"`
	GroupPicture     []byte   `json:"groupPicture"`
	GroupPictureType string   `json:"groupPictureType"`
}

type AddMemberToGroupRequest struct {
	ChatroomId string   `json:"chatroomId" binding:"required"`
	Usernames  []string `json:"usernames" binding:"required"`
}

type RemoveMemberFromGroupRequest struct {
	ChatroomId string   `json:"chatroomId" binding:"required"`
	Usernames  []string `json:"usernames" binding:"required"`
}

type UnsendMessageRequest struct {
	MessageId string `json:"messageId" binding:"required"`
}

type DeleteChatHistoryRequest struct {
	ChatroomId string `json:"chatroomId" binding:"required"`
}
