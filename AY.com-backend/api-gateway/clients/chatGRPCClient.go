package clients

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/pb/chat"
	"github.com/RyeT7/WEB-RU-242/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ChatServiceClient struct {
	client chat.ChatServiceClient
	conn   *grpc.ClientConn
}

func NewChatServiceClient() (*ChatServiceClient, error) {
	chatServiceAddr, err := util.Getenv("CHAT_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(chatServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := chat.NewChatServiceClient(conn)

	return &ChatServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *ChatServiceClient) CreateChatroomPrivate(ctx context.Context, req *chat.CreateChatroomPrivateRequest) (*chat.CreateChatroomPrivateResponse, error) {
	return c.client.CreateChatroomPrivate(ctx, req)
}

func (c *ChatServiceClient) CreateChatroomGroup(ctx context.Context, req *chat.CreateChatroomGroupRequest) (*chat.CreateChatroomGroupResponse, error) {
	return c.client.CreateChatroomGroup(ctx, req)
}

func (c *ChatServiceClient) GetChatroomsByUser(ctx context.Context, req *chat.GetChatroomsByUserRequest) (*chat.GetChatroomsByUserResponse, error) {
	return c.client.GetChatroomsByUser(ctx, req)
}

func (c *ChatServiceClient) GetChatroomHistory(ctx context.Context, req *chat.GetChatroomHistoryRequest) (*chat.GetChatroomHistoryResponse, error) {
	return c.client.GetChatroomHistory(ctx, req)
}

func (c *ChatServiceClient) SendMessage(ctx context.Context, req *chat.SendMessageRequest) (*chat.SendMessageResponse, error) {
	return c.client.SendMessage(ctx, req)
}

func (c *ChatServiceClient) AddMemberToGroup(ctx context.Context, req *chat.AddMemberToGroupRequest) (*chat.AddMemberToGroupResponse, error) {
	return c.client.AddMemberToGroup(ctx, req)
}

func (c *ChatServiceClient) RemoveMemberFromGroup(ctx context.Context, req *chat.RemoveMemberFromGroupRequest) (*chat.RemoveMemberFromGroupResponse, error) {
	return c.client.RemoveMemberFromGroup(ctx, req)
}

func (c *ChatServiceClient) UnsendMessage(ctx context.Context, req *chat.UnsendMessageRequest) (*chat.UnsendMessageResponse, error) {
	return c.client.UnsendMessage(ctx, req)
}

func (c *ChatServiceClient) GetChatroomMembers(ctx context.Context, req *chat.GetChatroomMembersRequest) (*chat.GetChatroomMembersResponse, error) {
	return c.client.GetChatroomMembers(ctx, req)
}

func (c *ChatServiceClient) DeleteChatHistory(ctx context.Context, req *chat.DeleteChatHistoryRequest) (*chat.DeleteChatHistoryResponse, error) {
	return c.client.DeleteChatHistory(ctx, req)
}
