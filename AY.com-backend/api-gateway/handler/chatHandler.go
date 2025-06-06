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

func (h *ChatHandler) GetChatroomsByUser(c *gin.Context) {
	userId, exists := c.Get("CTX_USER_KEY")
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

	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func (h *ChatHandler) CreateChatroomPrivate(c *gin.Context) {
	userId, exists := c.Get("CTX_USER_KEY")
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
	userId, exists := c.Get("CTX_USER_KEY")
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
		UserIds: userIds,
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
