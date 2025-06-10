package controller

import (
	"context"
	"fmt"
	"strings"

	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/media-service/pb/media"
	"google.golang.org/grpc"
)

type MediaGRPCHandler struct {
	repository *repository.MediaRepository
	media.UnimplementedMediaServiceServer
}

func NewMediaGRPCHandler(grpc *grpc.Server, repository *repository.MediaRepository) {
	gRPCHandler := &MediaGRPCHandler{
		repository: repository,
	}

	media.RegisterMediaServiceServer(grpc, gRPCHandler)
}

func GetFileExtension(contentType string) string {
	if contentType == "" {
		return "bin"
	}

	extensions := map[string]string{
		"image/jpeg": "jpg",
		"image/jpg":  "jpg",
		"image/png":  "png",
		"image/gif":  "gif",
		"image/webp": "webp",
		"video/mp4":  "mp4",
	}

	ext, ok := extensions[contentType]

	if ok {
		return ext
	}

	if strings.Contains(contentType, ";") {
		baseType := strings.Split(contentType, ";")[0]
		ext, ok = extensions[strings.TrimSpace(baseType)]
		if ok {
			return ext
		}
	}

	return "bin"
}

func (h *MediaGRPCHandler) UploadProfilePicture(ctx context.Context, req *media.UploadProfilePictureRequest) (*media.UploadProfilePictureResponse, error) {
	if len(req.Image) == 0 {
		return &media.UploadProfilePictureResponse{
			Status:   true,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("%s/profile_pic_%s.%s", req.UserID, req.UserID, extension)

	url, err := h.repository.UploadFile(file, req.Image, req.ContentType)

	if err != nil {
		return &media.UploadProfilePictureResponse{
			Status:   true,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}, nil
	}

	return &media.UploadProfilePictureResponse{
		Status:   true,
		ImageURL: url,
	}, nil
}

func (h *MediaGRPCHandler) UploadBanner(ctx context.Context, req *media.UploadBannerRequest) (*media.UploadBannerResponse, error) {
	if len(req.Image) == 0 {
		return &media.UploadBannerResponse{
			Status:   false,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("%s/banner_%s.%s", req.UserID, req.UserID, extension)

	url, err := h.repository.UploadFile(file, req.Image, req.ContentType)

	if err != nil {
		return &media.UploadBannerResponse{
			Status:   false,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	return &media.UploadBannerResponse{
		Status:   true,
		ImageURL: url,
	}, nil
}

func (h *MediaGRPCHandler) UploadTweetMedia(ctx context.Context, req *media.UploadTweetMediaRequest) (*media.UploadTweetMediaResponse, error) {
	if len(req.Media) == 0 {
		return &media.UploadTweetMediaResponse{
			Status:   true,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("%s/tweet_%s/%s_%d.%s", req.UserID, req.TweetID, req.TweetID, req.Index, extension)

	url, err := h.repository.UploadFile(file, req.Media, req.ContentType)

	if err != nil {
		return &media.UploadTweetMediaResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	return &media.UploadTweetMediaResponse{
		Status:   true,
		MediaURL: url,
	}, nil
}

func (h *MediaGRPCHandler) UploadChatroomPicture(ctx context.Context, req *media.UploadChatroomPictureRequest) (*media.UploadChatroomPictureResponse, error) {
	if len(req.Media) == 0 {
		return &media.UploadChatroomPictureResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("chatroom/%s/chatroom_pic_%s.%s", req.ChatroomID, req.ChatroomID, extension)

	url, err := h.repository.UploadFile(file, req.Media, req.ContentType)

	if err != nil {
		return &media.UploadChatroomPictureResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	return &media.UploadChatroomPictureResponse{
		Status:   true,
		MediaURL: url,
	}, nil
}

func (h *MediaGRPCHandler) UploadChatMessageMedia(ctx context.Context, req *media.UploadChatMessageMediaRequest) (*media.UploadChatMessageMediaResponse, error) {
	if len(req.Media) == 0 {
		return &media.UploadChatMessageMediaResponse{
			Status:   true,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("chatroom/%s/chat/message_%s.%s", req.ChatroomID, req.MessageID, extension)

	url, err := h.repository.UploadFile(file, req.Media, req.ContentType)

	if err != nil {
		return &media.UploadChatMessageMediaResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}, nil
	}

	return &media.UploadChatMessageMediaResponse{
		Status:   true,
		MediaURL: url,
	}, nil
}

func (h *MediaGRPCHandler) UploadCommunityPicture(ctx context.Context, req *media.UploadCommunityPictureRequest) (*media.UploadCommunityPictureResponse, error) {
	if len(req.Picture) == 0 {
		return &media.UploadCommunityPictureResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("community/%s/icon_%s.%s", req.CommunityId, req.CommunityId, extension)

	url, err := h.repository.UploadFile(file, req.Picture, req.ContentType)

	if err != nil {
		return &media.UploadCommunityPictureResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}, nil
	}

	return &media.UploadCommunityPictureResponse{
		Status:     true,
		PictureURL: url,
	}, nil
}

func (h *MediaGRPCHandler) UploadCommunityBanner(ctx context.Context, req *media.UploadCommunityBannerRequest) (*media.UploadCommunityBannerResponse, error) {
	if len(req.Picture) == 0 {
		return &media.UploadCommunityBannerResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("community/%s/banner_%s.%s", req.CommunityId, req.CommunityId, extension)

	url, err := h.repository.UploadFile(file, req.Picture, req.ContentType)

	if err != nil {
		return &media.UploadCommunityBannerResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}, nil
	}

	return &media.UploadCommunityBannerResponse{
		Status:     true,
		PictureURL: url,
	}, nil
}
