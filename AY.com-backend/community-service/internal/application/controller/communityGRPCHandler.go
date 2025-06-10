package controller

import (
	"context"
	"errors"

	"github.com/RyeT7/WEB-RU-242/community/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/community/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/community/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/community/pb/community"
	"github.com/RyeT7/WEB-RU-242/community/pb/media"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type CommunityGRPCHandler struct {
	communityRepository repository.CommunityRepository
	mediaClient         services.MediaServiceClient
	community.UnimplementedCommunityServiceServer
}

func NewCommunityGRPCHandler(grpc *grpc.Server, communityRepository repository.CommunityRepository, media services.MediaServiceClient) {
	gRPCHandler := &CommunityGRPCHandler{
		communityRepository: communityRepository,
		mediaClient:         media,
	}

	community.RegisterCommunityServiceServer(grpc, gRPCHandler)
}

func (h *CommunityGRPCHandler) CreateCommunity(ctx context.Context, req *community.CreateCommunityRequest) (*community.CreateCommunityResponse, error) {
	communityId := uuid.New()

	iconReq := media.UploadCommunityPictureRequest{
		CommunityId: communityId.String(),
		Picture:     req.Icon,
		ContentType: req.IconType,
	}

	tempIcon, err := h.mediaClient.UploadCommunityPicture(ctx, &iconReq)
	if err != nil {
		return &community.CreateCommunityResponse{}, err
	}

	iconURL := tempIcon.PictureURL

	bannerReq := media.UploadCommunityBannerRequest{
		CommunityId: communityId.String(),
		Picture:     req.Icon,
		ContentType: req.IconType,
	}

	tempBanner, err := h.mediaClient.UploadCommunityBanner(ctx, &bannerReq)
	if err != nil {
		return &community.CreateCommunityResponse{}, err
	}

	bannerURL := tempBanner.PictureURL

	comm := entities.Community{
		CommunityId: communityId,
		Name:        req.CommunityName,
		Description: req.Description,
		Icon:        iconURL,
		Banner:      bannerURL,
		Categories:  req.Category,
		Rules:       req.Rules,
	}

	commDetail := entities.CommunityDetail{
		CommunityId: communityId,
		MemberId:    uuid.MustParse(req.UserId),
		Role:        "owner",
	}

	err = h.communityRepository.CreateCommunity(ctx, comm, commDetail)
	if err != nil {
		return &community.CreateCommunityResponse{}, err
	}

	return &community.CreateCommunityResponse{
		Status: true,
	}, err
}

func (h *CommunityGRPCHandler) GetCommunities(ctx context.Context, req *community.GetCommunitiesRequest) (*community.GetCommunitiesResponse, error) {
	c, err := h.communityRepository.GetCommunities(ctx, req.ByUser, req.UserId, req.ByCategories, req.Categories, req.ByTitle, req.Title)
	if err != nil {
		return &community.GetCommunitiesResponse{}, err
	}

	communities := make([]*community.Community, 0)

	for _, comm := range c {
		m, err := h.communityRepository.GetCommunityMembers(ctx, comm.CommunityId.String())
		if err != nil {
			return &community.GetCommunitiesResponse{}, err
		}

		members := make([]*community.Member, 0)

		userJoined := false
		for _, mem := range m {
			if mem.MemberId.String() == req.UserId {
				userJoined = true
			}

			members = append(members, &community.Member{
				UserId: mem.MemberId.String(),
				Role:   mem.Role,
			})
		}

		communities = append(communities, &community.Community{
			CommunityId:   comm.CommunityId.String(),
			CommunityName: comm.Name,
			Description:   comm.Description,
			Icon:          comm.Icon,
			Category:      comm.Categories,
			Banner:        comm.Banner,
			MemberCount:   comm.MemberCount,
			Members:       members,
			Joined:        userJoined,
		})
	}

	return &community.GetCommunitiesResponse{
		Status:      true,
		Communities: communities,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityById(ctx context.Context, req *community.GetCommunityByIdRequest) (*community.GetCommunityByIdResponse, error) {
	c, err := h.communityRepository.GetCommunityById(ctx, req.CommunityId)
	if err != nil {
		return &community.GetCommunityByIdResponse{}, err
	}

	m, err := h.communityRepository.GetCommunityMembers(ctx, req.CommunityId)
	if err != nil {
		return &community.GetCommunityByIdResponse{}, err
	}

	userJoined := false
	members := make([]*community.Member, 0)

	for _, mem := range m {
		if req.UserId == mem.MemberId.String() {
			userJoined = true
		}

		members = append(members, &community.Member{
			UserId: mem.MemberId.String(),
			Role:   mem.Role,
		})
	}

	return &community.GetCommunityByIdResponse{
		Status: false,
		Community: &community.Community{
			CommunityId:   c.CommunityId.String(),
			CommunityName: c.Name,
			Description:   c.Description,
			Icon:          c.Icon,
			Category:      c.Categories,
			Banner:        c.Banner,
			MemberCount:   c.MemberCount,
			Members:       members,
			Joined:        userJoined,
		},
	}, nil
}

func (h *CommunityGRPCHandler) RequestJoinCommunity(ctx context.Context, req *community.RequestJoinCommunityRequest) (*community.RequestJoinCommunityResponse, error) {
	err := h.communityRepository.JoinCommunity(ctx, uuid.MustParse(req.CommunityId), uuid.MustParse(req.UserId))
	if err != nil && !errors.Is(err, gorm.ErrDuplicatedKey) {
		return &community.RequestJoinCommunityResponse{}, err
	}

	return &community.RequestJoinCommunityResponse{
		Status: true,
	}, nil
}

func (h *CommunityGRPCHandler) UpdateJoinRequest(ctx context.Context, req *community.UpdateJoinRequestRequest) (*community.UpdateJoinRequestResponse, error) {
	err := h.communityRepository.UpdateJoinRequest(ctx, req.CommunityId, req.UserId, req.Accepted)
	if err != nil {
		return &community.UpdateJoinRequestResponse{}, err
	}

	return &community.UpdateJoinRequestResponse{
		Status: true,
	}, nil
}

func (h *CommunityGRPCHandler) UpdateMemberRole(ctx context.Context, req *community.UpdateMemberRoleRequest) (*community.UpdateMemberRoleResponse, error) {
	err := h.communityRepository.UpdateMemberRole(ctx, req.CommunityId, req.MemberId, req.Promoted)
	if err != nil {
		return &community.UpdateMemberRoleResponse{}, err
	}

	return &community.UpdateMemberRoleResponse{
		Status: true,
	}, nil
}
