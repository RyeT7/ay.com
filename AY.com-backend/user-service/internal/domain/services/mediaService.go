package services

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/util"
	"github.com/RyeT7/WEB-RU-242/pb/media"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewGRPCClient(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return conn, nil
}

type MediaServiceClient struct {
	client media.MediaServiceClient
	conn   *grpc.ClientConn
}

func NewMediaServiceClient() (*MediaServiceClient, error) {
	userServiceAddr, err := util.Getenv("MEDIA_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := media.NewMediaServiceClient(conn)

	return &MediaServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *MediaServiceClient) UploadProfilePicture(ctx context.Context, req *media.UploadProfilePictureRequest) (*media.UploadProfilePictureResponse, error) {
	return c.client.UploadProfilePicture(ctx, req)
}

func (c *MediaServiceClient) UploadBanner(ctx context.Context, req *media.UploadBannerRequest) (*media.UploadBannerResponse, error) {
	return c.client.UploadBanner(ctx, req)
}
