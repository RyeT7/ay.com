package controller

import (
	"context"
	"fmt"
	"strings"

	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/logger"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/media-service/pb/media"
	"go.uber.org/zap"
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
	logger.LogGRPCRequest("UploadProfilePicture", req.UserID,
		zap.String("content_type", req.ContentType),
		zap.Int("image_size", len(req.Image)))

	if len(req.Image) == 0 {
		logger.Warn("Empty image received for profile picture upload",
			zap.String("user_id", req.UserID))

		response := &media.UploadProfilePictureResponse{
			Status:   true,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}

		logger.LogGRPCResponse("UploadProfilePicture", req.UserID, true,
			zap.String("image_url", response.ImageURL),
			zap.String("reason", "empty_image_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("%s/profile_pic_%s.%s", req.UserID, req.UserID, extension)

	logger.Debug("Uploading profile picture",
		zap.String("user_id", req.UserID),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Image, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadProfilePicture", req.UserID, err,
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadProfilePictureResponse{
			Status:   true,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}

		logger.LogGRPCResponse("UploadProfilePicture", req.UserID, false,
			zap.String("image_url", response.ImageURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadProfilePictureResponse{
		Status:   true,
		ImageURL: url,
	}

	logger.LogGRPCResponse("UploadProfilePicture", req.UserID, true,
		zap.String("image_url", url),
		zap.String("file_path", file))

	return response, nil
}

func (h *MediaGRPCHandler) UploadBanner(ctx context.Context, req *media.UploadBannerRequest) (*media.UploadBannerResponse, error) {
	logger.LogGRPCRequest("UploadBanner", req.UserID,
		zap.String("content_type", req.ContentType),
		zap.Int("image_size", len(req.Image)))

	if len(req.Image) == 0 {
		logger.Warn("Empty image received for banner upload",
			zap.String("user_id", req.UserID))

		response := &media.UploadBannerResponse{
			Status:   false,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadBanner", req.UserID, true,
			zap.String("image_url", response.ImageURL),
			zap.String("reason", "empty_image_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("%s/banner_%s.%s", req.UserID, req.UserID, extension)

	logger.Debug("Uploading banner",
		zap.String("user_id", req.UserID),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Image, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadBanner", req.UserID, err,
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadBannerResponse{
			Status:   false,
			ImageURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadBanner", req.UserID, false,
			zap.String("image_url", response.ImageURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadBannerResponse{
		Status:   true,
		ImageURL: url,
	}

	logger.LogGRPCResponse("UploadBanner", req.UserID, true,
		zap.String("image_url", url),
		zap.String("file_path", file))
	return response, nil
}

func (h *MediaGRPCHandler) UploadTweetMedia(ctx context.Context, req *media.UploadTweetMediaRequest) (*media.UploadTweetMediaResponse, error) {
	logger.LogGRPCRequest("UploadTweetMedia", req.UserID,
		zap.String("tweet_id", req.TweetID),
		zap.String("content_type", req.ContentType),
		zap.Int64("index", req.Index),
		zap.Int("media_size", len(req.Media)))

	if len(req.Media) == 0 {
		logger.Warn("Empty media received for tweet media upload",
			zap.String("user_id", req.UserID),
			zap.String("tweet_id", req.TweetID))

		response := &media.UploadTweetMediaResponse{
			Status:   true,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadTweetMedia", req.UserID, true,
			zap.String("media_url", response.MediaURL),
			zap.String("reason", "empty_media_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("%s/tweet_%s/%s_%d.%s", req.UserID, req.TweetID, req.TweetID, req.Index, extension)

	logger.Debug("Uploading tweet media",
		zap.String("user_id", req.UserID),
		zap.String("tweet_id", req.TweetID),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Media, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadTweetMedia", req.UserID, err,
			zap.String("tweet_id", req.TweetID),
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadTweetMediaResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadTweetMedia", req.UserID, false,
			zap.String("media_url", response.MediaURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadTweetMediaResponse{
		Status:   true,
		MediaURL: url,
	}

	logger.LogGRPCResponse("UploadTweetMedia", req.UserID, true,
		zap.String("media_url", url),
		zap.String("tweet_id", req.TweetID),
		zap.String("file_path", file))

	return response, nil
}

func (h *MediaGRPCHandler) UploadChatroomPicture(ctx context.Context, req *media.UploadChatroomPictureRequest) (*media.UploadChatroomPictureResponse, error) {
	logger.LogGRPCRequest("UploadChatroomPicture", "",
		zap.String("chatroom_id", req.ChatroomID),
		zap.String("content_type", req.ContentType),
		zap.Int("media_size", len(req.Media)))

	if len(req.Media) == 0 {
		logger.Warn("Empty media received for chatroom picture upload",
			zap.String("chatroom_id", req.ChatroomID))

		response := &media.UploadChatroomPictureResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadChatroomPicture", "", true,
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("media_url", response.MediaURL),
			zap.String("reason", "empty_media_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("chatroom/%s/chatroom_pic_%s.%s", req.ChatroomID, req.ChatroomID, extension)

	logger.Debug("Uploading chatroom picture",
		zap.String("chatroom_id", req.ChatroomID),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Media, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadChatroomPicture", "", err,
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadChatroomPictureResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadChatroomPicture", "", false,
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("media_url", response.MediaURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadChatroomPictureResponse{
		Status:   true,
		MediaURL: url,
	}

	logger.LogGRPCResponse("UploadChatroomPicture", "", true,
		zap.String("chatroom_id", req.ChatroomID),
		zap.String("media_url", url),
		zap.String("file_path", file))

	return response, nil
}

func (h *MediaGRPCHandler) UploadChatMessageMedia(ctx context.Context, req *media.UploadChatMessageMediaRequest) (*media.UploadChatMessageMediaResponse, error) {
	logger.LogGRPCRequest("UploadChatMessageMedia", "",
		zap.String("chatroom_id", req.ChatroomID),
		zap.String("message_id", req.MessageID),
		zap.String("content_type", req.ContentType),
		zap.Int("media_size", len(req.Media)))

	if len(req.Media) == 0 {
		logger.Warn("Empty media received for chat message media upload",
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("message_id", req.MessageID))

		response := &media.UploadChatMessageMediaResponse{
			Status:   true,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadChatMessageMedia", "", true,
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("message_id", req.MessageID),
			zap.String("media_url", response.MediaURL),
			zap.String("reason", "empty_media_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("chatroom/%s/chat/message_%s.%s", req.ChatroomID, req.MessageID, extension)

	logger.Debug("Uploading chat message media",
		zap.String("chatroom_id", req.ChatroomID),
		zap.String("message_id", req.MessageID),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Media, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadChatMessageMedia", "", err,
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("message_id", req.MessageID),
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadChatMessageMediaResponse{
			Status:   false,
			MediaURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg",
		}

		logger.LogGRPCResponse("UploadChatMessageMedia", "", false,
			zap.String("chatroom_id", req.ChatroomID),
			zap.String("message_id", req.MessageID),
			zap.String("media_url", response.MediaURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadChatMessageMediaResponse{
		Status:   true,
		MediaURL: url,
	}

	logger.LogGRPCResponse("UploadChatMessageMedia", "", true,
		zap.String("chatroom_id", req.ChatroomID),
		zap.String("message_id", req.MessageID),
		zap.String("media_url", url),
		zap.String("file_path", file))

	return response, nil
}

func (h *MediaGRPCHandler) UploadCommunityPicture(ctx context.Context, req *media.UploadCommunityPictureRequest) (*media.UploadCommunityPictureResponse, error) {
	logger.LogGRPCRequest("UploadCommunityPicture", "",
		zap.String("community_id", req.CommunityId),
		zap.String("content_type", req.ContentType),
		zap.Int("picture_size", len(req.Picture)))

	if len(req.Picture) == 0 {
		logger.Warn("Empty picture received for community picture upload",
			zap.String("community_id", req.CommunityId))

		response := &media.UploadCommunityPictureResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}

		logger.LogGRPCResponse("UploadCommunityPicture", "", true,
			zap.String("community_id", req.CommunityId),
			zap.String("picture_url", response.PictureURL),
			zap.String("reason", "empty_picture_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("community/%s/icon_%s.%s", req.CommunityId, req.CommunityId, extension)

	logger.Debug("Uploading community picture",
		zap.String("community_id", req.CommunityId),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Picture, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadCommunityPicture", "", err,
			zap.String("community_id", req.CommunityId),
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadCommunityPictureResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}

		logger.LogGRPCResponse("UploadCommunityPicture", "", false,
			zap.String("community_id", req.CommunityId),
			zap.String("picture_url", response.PictureURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadCommunityPictureResponse{
		Status:     true,
		PictureURL: url,
	}

	logger.LogGRPCResponse("UploadCommunityPicture", "", true,
		zap.String("community_id", req.CommunityId),
		zap.String("picture_url", url),
		zap.String("file_path", file))

	return response, nil
}

func (h *MediaGRPCHandler) UploadCommunityBanner(ctx context.Context, req *media.UploadCommunityBannerRequest) (*media.UploadCommunityBannerResponse, error) {
	logger.LogGRPCRequest("UploadCommunityBanner", "",
		zap.String("community_id", req.CommunityId),
		zap.String("content_type", req.ContentType),
		zap.Int("picture_size", len(req.Picture)))

	if len(req.Picture) == 0 {
		logger.Warn("Empty picture received for community banner upload",
			zap.String("community_id", req.CommunityId))

		response := &media.UploadCommunityBannerResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}

		logger.LogGRPCResponse("UploadCommunityBanner", "", true,
			zap.String("community_id", req.CommunityId),
			zap.String("picture_url", response.PictureURL),
			zap.String("reason", "empty_picture_default_used"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("community/%s/banner_%s.%s", req.CommunityId, req.CommunityId, extension)

	logger.Debug("Uploading community banner",
		zap.String("community_id", req.CommunityId),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Picture, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadCommunityBanner", "", err,
			zap.String("community_id", req.CommunityId),
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadCommunityBannerResponse{
			Status:     true,
			PictureURL: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
		}

		logger.LogGRPCResponse("UploadCommunityBanner", "", false,
			zap.String("community_id", req.CommunityId),
			zap.String("picture_url", response.PictureURL),
			zap.String("reason", "upload_failed_default_used"))

		return response, nil
	}

	response := &media.UploadCommunityBannerResponse{
		Status:     true,
		PictureURL: url,
	}

	logger.LogGRPCResponse("UploadCommunityBanner", "", true,
		zap.String("community_id", req.CommunityId),
		zap.String("picture_url", url),
		zap.String("file_path", file))

	return response, nil
}

func (h *MediaGRPCHandler) UploadPremiumPicture(ctx context.Context, req *media.UploadPremiumPictureRequest) (*media.UploadPremiumPictureResponse, error) {
	logger.LogGRPCRequest("UploadPremiumPicture", req.UserID,
		zap.String("content_type", req.ContentType),
		zap.Int("picture_size", len(req.Picture)))

	if len(req.Picture) == 0 {
		logger.Warn("Empty picture received for premium picture upload",
			zap.String("user_id", req.UserID))

		response := &media.UploadPremiumPictureResponse{
			Status:     false,
			PictureURL: "",
		}

		logger.LogGRPCResponse("UploadPremiumPicture", req.UserID, false,
			zap.String("reason", "empty_picture"))

		return response, nil
	}

	extension := GetFileExtension(req.ContentType)
	file := fmt.Sprintf("premium/%s/verification_%s.%s", req.UserID, req.UserID, extension)

	logger.Debug("Uploading premium verification picture",
		zap.String("user_id", req.UserID),
		zap.String("file_path", file),
		zap.String("extension", extension))

	url, err := h.repository.UploadFile(file, req.Picture, req.ContentType)

	if err != nil {
		logger.LogGRPCError("UploadPremiumPicture", req.UserID, err,
			zap.String("file_path", file),
			zap.String("content_type", req.ContentType))

		response := &media.UploadPremiumPictureResponse{
			Status:     false,
			PictureURL: "",
		}

		logger.LogGRPCResponse("UploadPremiumPicture", req.UserID, false,
			zap.String("reason", "upload_failed"))

		return response, nil
	}

	response := &media.UploadPremiumPictureResponse{
		Status:     true,
		PictureURL: url,
	}

	logger.LogGRPCResponse("UploadPremiumPicture", req.UserID, true,
		zap.String("picture_url", url),
		zap.String("file_path", file))

	return response, nil
}
