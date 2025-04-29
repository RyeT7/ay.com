package services

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/pb/email"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type EmailServiceClient struct {
	client email.EmailServiceClient
	conn   *grpc.ClientConn
}

func NewEmailServiceClient() (*EmailServiceClient, error) {
	userServiceAddr, err := config.Getenv("EMAIL_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := email.NewEmailServiceClient(conn)

	return &EmailServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *EmailServiceClient) SendMessage(ctx context.Context, req *email.SendEmailRequest) (*email.SendEmailResponse, error) {
	return c.client.SendMessage(ctx, req)
}
