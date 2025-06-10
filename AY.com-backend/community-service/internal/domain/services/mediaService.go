package services

import (
	"context"
	"os"
	"time"

	"github.com/RyeT7/WEB-RU-242/community/pb/media"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MediaServiceClient struct {
	client media.MediaServiceClient
	conn   *grpc.ClientConn
}

func NewMediaServiceClient() (*MediaServiceClient, error) {
	userServiceAddr := os.Getenv("MEDIA_SERVICE_ADDR")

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

func (c *MediaServiceClient) UploadCommunityPicture(ctx context.Context, req *media.UploadCommunityPictureRequest) (*media.UploadCommunityPictureResponse, error) {
	return c.client.UploadCommunityPicture(ctx, req)
}

func (c *MediaServiceClient) UploadCommunityBanner(ctx context.Context, req *media.UploadCommunityBannerRequest) (*media.UploadCommunityBannerResponse, error) {
	return c.client.UploadCommunityBanner(ctx, req)
}
