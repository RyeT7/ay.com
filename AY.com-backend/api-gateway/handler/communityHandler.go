package handler

import "github.com/RyeT7/WEB-RU-242/clients"

type CommunityHandler struct {
	client     *clients.CommunityServiceClient
	userClient *clients.UserServiceClient
}

func NewCommunityHandler(client *clients.CommunityServiceClient, userClient *clients.UserServiceClient) CommunityHandler {
	return CommunityHandler{
		client:     client,
		userClient: userClient,
	}
}
