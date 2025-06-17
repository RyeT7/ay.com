package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/chat"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	client     *clients.ChatServiceClient
	userClient *clients.UserServiceClient
}

func NewChatHandler(client *clients.ChatServiceClient, userClient *clients.UserServiceClient) ChatHandler {
	return ChatHandler{
		client:     client,
		userClient: userClient,
	}
}

// GetChatroomsByUser godoc
// @Summary Get user's chatrooms
// @Description Retrieve all chatrooms for the authenticated user, including private and group chats
// @Tags chat
// @Produce json
// @Success 200 {object} map[string]interface{} "Success response with chatrooms data"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user id not found"
// @Failure 500 {object} map[string]interface{} "Internal server error - chat or user service failure"
// @Security BearerAuth
// @Router /api/chat/get-chatrooms [get]
func (h *ChatHandler) GetChatroomsByUser(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	req := &chat.GetChatroomsByUserRequest{
		UserId: userId.(string),
	}

	resp, err := h.client.GetChatroomsByUser(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	dto := make([]entities.Chatroom, 0)
	for _, chat := range resp.Chatrooms {
		if chat.Type == "" {
			reqU := &user.GetUserRequest{
				UserID: chat.ChatroomName,
			}
			user, err := h.userClient.GetUser(context.Background(), reqU)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
				return
			}

			dto = append(dto, entities.Chatroom{
				ChatroomId:      chat.ChatroomId,
				ChatroomName:    user.User.Name,
				ChatroomHandler: user.User.Username,
				ChatroomPicture: user.User.ProfilePicture,
				Type:            chat.Type,
				LastMessage:     chat.LastMessage,
				LastMessageTime: chat.LastMessageTime,
			})
		} else {
			dto = append(dto, entities.Chatroom{
				ChatroomId:      chat.ChatroomId,
				ChatroomName:    chat.ChatroomName,
				ChatroomHandler: "",
				ChatroomPicture: chat.ChatroomPicture,
				Type:            chat.Type,
				LastMessage:     chat.LastMessage,
				LastMessageTime: chat.LastMessageTime,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": entities.GetChatroomsByUserResponse{
			Chatrooms: dto,
		},
	})
}

func (h *ChatHandler) CreateChatroomPrivate(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.CreateChatroomPrivateRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	withUserId, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
		Username: req.WithUser,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "target user does not exist"})
		return
	}

	userIds := make([]string, 0)
	userIds = append(userIds, userId.(string))
	userIds = append(userIds, withUserId.User.UserID)

	reqP := &chat.CreateChatroomPrivateRequest{
		UserIds: userIds,
	}

	resp, err := h.client.CreateChatroomPrivate(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func (h *ChatHandler) CreateChatroomGroup(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.CreateChatroomGroupRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	userIds := make([]string, 0)
	userIds = append(userIds, userId.(string))

	for _, u := range req.WithUsers {
		withUserId, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
			Username: u,
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "target user does not exist"})
			return
		}

		userIds = append(userIds, withUserId.User.UserID)
	}

	reqP := &chat.CreateChatroomGroupRequest{
		UserIds:          userIds,
		Name:             req.Name,
		GroupPicture:     req.GroupPicture,
		GroupPictureType: req.GroupPictureType,
	}

	resp, err := h.client.CreateChatroomGroup(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func (h *ChatHandler) GetChatroomHistory(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	chatroomId := c.Param("chatroomId")

	req := &chat.GetChatroomHistoryRequest{
		ChatroomId: chatroomId,
		SenderId:   userId.(string),
	}

	resp, err := h.client.GetChatroomHistory(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": fmt.Sprintf("chat service failure: %v", err),
		})
		return
	}

	var dto entities.ChatroomHistory
	messages := make([]entities.Message, 0)
	for _, m := range resp.Messages {
		reqM := &user.GetUserRequest{
			UserID: m.SenderId,
		}

		senderName := "User Not Available"
		senderPicture := "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg"

		sender, err := h.userClient.GetUser(context.Background(), reqM)
		if err == nil {
			senderName = sender.User.Name
			senderPicture = sender.User.ProfilePicture
		}

		messages = append(messages, entities.Message{
			MessageId:     m.MessageId,
			ChatroomId:    chatroomId,
			SenderPicture: senderPicture,
			SenderName:    senderName,
			Message:       m.MessageContent,
			Media:         m.Media,
			IsSender:      m.IsSender,
			CreatedAt:     m.CreatedAt,
		})
	}

	if resp.Type == "" {
		reqU := &user.GetUserRequest{
			UserID: resp.ChatroomName,
		}
		u, err := h.userClient.GetUser(context.Background(), reqU)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
			return
		}

		dto = entities.ChatroomHistory{
			ChatroomId:      resp.ChatroomId,
			ChatroomName:    u.User.Name,
			ChatroomHandler: u.User.Username,
			ChatroomPicture: u.User.ProfilePicture,
			Type:            resp.Type,
			Messages:        messages,
		}
	} else {
		dto = entities.ChatroomHistory{
			ChatroomId:      resp.ChatroomId,
			ChatroomName:    resp.ChatroomName,
			ChatroomHandler: "",
			ChatroomPicture: resp.ChatroomPicture,
			Type:            resp.Type,
			Messages:        messages,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": dto,
	})
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.SendMessageRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request to send message"})
		return
	}

	reqP := &chat.SendMessageRequest{
		ChatroomId:     req.ChatroomId,
		SenderId:       userId.(string),
		MessageContent: req.Message,
	}

	if req.Media != nil {
		reqP.Media = &chat.ChatMedia{
			Media: req.Media.Media,
			Type:  req.Media.MediaType,
		}
	}

	resp, err := h.client.SendMessage(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": resp,
	})
}

// AddMemberToGroup godoc
// @Summary Add members to a group chat
// @Description Add one or more users to an existing group chat. Only existing group members can add new members.
// @Tags chat
// @Accept json
// @Produce json
// @Param request body entities.AddMemberToGroupRequest true "Add member request"
// @Success 200 {object} map[string]interface{} "Success response"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid input or user not found"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user id not found"
// @Failure 403 {object} map[string]interface{} "Forbidden - not authorized to add members"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Security BearerAuth
// @Router /api/chat/add-member [post]
func (h *ChatHandler) AddMemberToGroup(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.AddMemberToGroupRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	userIds := make([]string, 0)
	for _, username := range req.Usernames {
		userResp, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
			Username: username,
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("user '%s' does not exist", username)})
			return
		}
		userIds = append(userIds, userResp.User.UserID)
	}

	reqP := &chat.AddMemberToGroupRequest{
		ChatroomId:  req.ChatroomId,
		UserIds:     userIds,
		RequesterId: userId.(string),
	}

	resp, err := h.client.AddMemberToGroup(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	if !resp.Status {
		c.JSON(http.StatusForbidden, gin.H{"message": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": resp.Message,
		"status":  resp.Status,
	})
}

// RemoveMemberFromGroup godoc
// @Summary Remove members from a group chat
// @Description Remove one or more users from an existing group chat. Only existing group members can remove members.
// @Tags chat
// @Accept json
// @Produce json
// @Param request body entities.RemoveMemberFromGroupRequest true "Remove member request"
// @Success 200 {object} map[string]interface{} "Success response"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid input or user not found"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user id not found"
// @Failure 403 {object} map[string]interface{} "Forbidden - not authorized to remove members"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Security BearerAuth
// @Router /api/chat/remove-member [post]
func (h *ChatHandler) RemoveMemberFromGroup(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.RemoveMemberFromGroupRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	userIds := make([]string, 0)
	for _, username := range req.Usernames {
		userResp, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
			Username: username,
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("user '%s' does not exist", username)})
			return
		}
		userIds = append(userIds, userResp.User.UserID)
	}

	reqP := &chat.RemoveMemberFromGroupRequest{
		ChatroomId:  req.ChatroomId,
		UserIds:     userIds,
		RequesterId: userId.(string),
	}

	resp, err := h.client.RemoveMemberFromGroup(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	if !resp.Status {
		c.JSON(http.StatusForbidden, gin.H{"message": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": resp.Message,
		"status":  resp.Status,
	})
}

// UnsendMessage godoc
// @Summary Unsend a message
// @Description Unsend a message within 1 minute of sending it. Only the sender can unsend their own messages.
// @Tags chat
// @Accept json
// @Produce json
// @Param request body entities.UnsendMessageRequest true "Unsend message request"
// @Success 200 {object} map[string]interface{} "Success response"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid input"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user id not found"
// @Failure 403 {object} map[string]interface{} "Forbidden - not authorized to unsend or time limit exceeded"
// @Failure 404 {object} map[string]interface{} "Message not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Security BearerAuth
// @Router /api/chat/unsend-message [post]
func (h *ChatHandler) UnsendMessage(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.UnsendMessageRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request"})
		return
	}

	reqP := &chat.UnsendMessageRequest{
		MessageId: req.MessageId,
		SenderId:  userId.(string),
	}

	resp, err := h.client.UnsendMessage(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	if !resp.Status {
		if resp.Message == "Message not found" {
			c.JSON(http.StatusNotFound, gin.H{"message": resp.Message})
			return
		}
		c.JSON(http.StatusForbidden, gin.H{"message": resp.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": resp.Message,
		"status":  resp.Status,
	})
}

func (h *ChatHandler) GetChatroomMembers(c *gin.Context) {
	chatroomId := c.Param("chatroomId")

	req := &chat.GetChatroomMembersRequest{
		ChatroomId: chatroomId,
	}

	resp, err := h.client.GetChatroomMembers(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	userReq := &user.GetAllUserProfilesRequest{
		ByProvidedIds: true,
		UserIds:       resp.UserIds,
	}

	userResp, err := h.userClient.GetAllUserProfiles(context.Background(), userReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"members": userResp.UserProfiles,
		},
	})
}

func (h *ChatHandler) GetAvailableUsers(c *gin.Context) {
	chatroomId := c.Param("chatroomId")

	req := &chat.GetChatroomMembersRequest{
		ChatroomId: chatroomId,
	}

	resp, err := h.client.GetChatroomMembers(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}
	memberUserReq := &user.GetAllUserProfilesRequest{
		ByProvidedIds: true,
		UserIds:       resp.UserIds,
	}

	memberUsersResp, err := h.userClient.GetAllUserProfiles(context.Background(), memberUserReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	userReq := &user.GetAllUserProfilesRequest{}

	allUsersResp, err := h.userClient.GetAllUserProfiles(context.Background(), userReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}
	memberNameSet := make(map[string]bool)
	for _, memberProfile := range memberUsersResp.UserProfiles {
		memberNameSet[memberProfile.Username] = true
	}

	var availableUsers []*user.UserProfile
	for _, userProfile := range allUsersResp.UserProfiles {
		if !memberNameSet[userProfile.Username] {
			availableUsers = append(availableUsers, userProfile)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"availableUsers": availableUsers,
		},
	})
}

// DeleteChatHistory godoc
// @Summary Delete chat history for user
// @Description Delete chat history for the authenticated user in a specific chatroom
// @Tags chat
// @Accept json
// @Produce json
// @Param request body entities.DeleteChatHistoryRequest true "Delete chat history request"
// @Success 200 {object} map[string]interface{} "Success response"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid input"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user id not found"
// @Failure 500 {object} map[string]interface{} "Internal server error - chat service failure"
// @Security BearerAuth
// @Router /api/chat/delete-history [delete]
func (h *ChatHandler) DeleteChatHistory(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.DeleteChatHistoryRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "request invalid"})
		return
	}

	reqP := &chat.DeleteChatHistoryRequest{
		ChatroomId: req.ChatroomId,
		UserId:     userId.(string),
	}

	resp, err := h.client.DeleteChatHistory(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("chat service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": resp.Message,
		"status":  resp.Status,
	})
}
