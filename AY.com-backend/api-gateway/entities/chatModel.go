package entities

type GetChatroomsByUserRequest struct {
	UserId string `json:"userId"`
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
	SenderId   string     `json:"senderId"`
	Message    string     `json:"message"`
	Media      *ChatMedia `json:"media,omitempty"`
}

type CreateChatroomPrivateRequest struct {
	WithUser string `json:"withUser"`
}

type CreateChatroomGroupRequest struct {
	WithUsers []string  `json:"withUsers"`
	Name      string    `json:"name"`
	Picture   ChatMedia `json:"picture"`
}
