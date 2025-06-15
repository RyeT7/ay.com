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
	"google.golang.org/protobuf/types/known/timestamppb"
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
	c, err := h.communityRepository.GetCommunities(ctx, req.ByUser, req.UserId, req.ByCategories, req.Categories, req.ByTitle, req.Title, []string{"accepted"}, req.UserFilterType, int(req.Page), int(req.Limit), req.ByPage)
	if err != nil {
		return &community.GetCommunitiesResponse{}, err
	}

	communities := make([]*community.Community, 0)

	for _, comm := range c {
		m, err := h.communityRepository.GetAllCommunityMembers(ctx, comm.CommunityId.String(), []string{"pending", "member", "moderator", "owner"})
		if err != nil {
			return &community.GetCommunitiesResponse{}, err
		}

		userJoined := false
		pending := false
		isOwner := false
		isModerator := false
		for _, mem := range m {
			if mem.MemberId.String() == req.UserId {
				if mem.Role == "moderator" {
					isModerator = true
					userJoined = true
				} else if mem.Role == "owner" {
					isOwner = true
					userJoined = true
				} else if mem.Role == "pending" {
					pending = true
				} else if mem.Role == "rejected" {
					//
				} else {
					userJoined = true
				}
				break
			}
		}

		communities = append(communities, &community.Community{
			CommunityId:   comm.CommunityId.String(),
			CommunityName: comm.Name,
			Description:   comm.Description,
			Icon:          comm.Icon,
			Category:      comm.Categories,
			Banner:        comm.Banner,
			MemberCount:   comm.MemberCount,
			Joined:        userJoined,
			Pending:       pending,
			IsModerator:   isModerator,
			IsOwner:       isOwner,
			CreatedAt:     timestamppb.New(comm.CreatedAt),
			Rules:         comm.Rules,
		})
	}

	return &community.GetCommunitiesResponse{
		Status:      true,
		Communities: communities,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityProposals(ctx context.Context, req *community.GetCommunityProposalsRequest) (*community.GetCommunityProposalsResponse, error) {
	c, err := h.communityRepository.GetCommunities(ctx, false, "", false, make([]string, 0), false, "", []string{"pending"}, "", int(req.Page), int(req.Limit), true)
	if err != nil {
		return &community.GetCommunityProposalsResponse{}, err
	}

	communities := make([]*community.Community, 0)

	for _, comm := range c {
		communities = append(communities, &community.Community{
			CommunityId:   comm.CommunityId.String(),
			CommunityName: comm.Name,
			Description:   comm.Description,
			Icon:          comm.Icon,
			Category:      comm.Categories,
			Banner:        comm.Banner,
			MemberCount:   comm.MemberCount,
			Pending:       false,
			Joined:        false,
			IsModerator:   false,
			IsOwner:       false,
			CreatedAt:     timestamppb.New(comm.CreatedAt),
			Rules:         comm.Rules,
		})
	}

	return &community.GetCommunityProposalsResponse{
		Status:      true,
		Communities: communities,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityById(ctx context.Context, req *community.GetCommunityByIdRequest) (*community.GetCommunityByIdResponse, error) {
	c, err := h.communityRepository.GetCommunityById(ctx, req.CommunityId)
	if err != nil {
		return &community.GetCommunityByIdResponse{}, err
	}

	m, err := h.communityRepository.GetAllCommunityMembers(ctx, req.CommunityId, []string{"pending", "member", "moderator", "owner"})
	if err != nil {
		return &community.GetCommunityByIdResponse{}, err
	}

	userJoined := false
	pending := false
	isOwner := false
	isModerator := false
	for _, mem := range m {
		if mem.MemberId.String() == req.UserId {
			if mem.Role == "moderator" {
				isModerator = true
				userJoined = true
			} else if mem.Role == "owner" {
				isOwner = true
				userJoined = true
			} else if mem.Role == "pending" {
				pending = true
			} else if mem.Role == "rejected" {
				//
			} else {
				userJoined = true
			}
			break
		}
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
			Joined:        userJoined,
			Pending:       pending,
			IsModerator:   isModerator,
			IsOwner:       isOwner,
			CreatedAt:     timestamppb.New(c.CreatedAt),
			Rules:         c.Rules,
		},
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityMember(ctx context.Context, req *community.GetCommunityMemberRequest) (*community.GetCommunityMemberResponse, error) {
	m, err := h.communityRepository.GetCommunityMembers(ctx, req.CommunityId, []string{"member"}, int(req.Page), int(req.Limit))
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return &community.GetCommunityMemberResponse{}, err
	}

	members := make([]*community.Member, 0)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &community.GetCommunityMemberResponse{
			Status:  true,
			Members: members,
		}, nil
	}

	for _, mem := range m {
		members = append(members, &community.Member{
			UserId: mem.MemberId.String(),
			Role:   mem.Role,
		})
	}

	return &community.GetCommunityMemberResponse{
		Status:  true,
		Members: members,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityModerator(ctx context.Context, req *community.GetCommunityModeratorRequest) (*community.GetCommunityModeratorResponse, error) {
	m, err := h.communityRepository.GetCommunityMembers(ctx, req.CommunityId, []string{"moderator", "owner"}, int(req.Page), int(req.Limit))
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return &community.GetCommunityModeratorResponse{}, err
	}

	members := make([]*community.Member, 0)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &community.GetCommunityModeratorResponse{
			Status:  true,
			Members: members,
		}, nil
	}

	for _, mem := range m {
		members = append(members, &community.Member{
			UserId: mem.MemberId.String(),
			Role:   mem.Role,
		})
	}

	return &community.GetCommunityModeratorResponse{
		Status:  true,
		Members: members,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityPending(ctx context.Context, req *community.GetCommunityPendingRequest) (*community.GetCommunityPendingResponse, error) {
	m, err := h.communityRepository.GetCommunityMembers(ctx, req.CommunityId, []string{"pending"}, int(req.Page), int(req.Limit))
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return &community.GetCommunityPendingResponse{}, err
	}

	members := make([]*community.Member, 0)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &community.GetCommunityPendingResponse{
			Status:  true,
			Members: members,
		}, nil
	}

	for _, mem := range m {
		members = append(members, &community.Member{
			UserId: mem.MemberId.String(),
			Role:   mem.Role,
		})
	}

	return &community.GetCommunityPendingResponse{
		Status:  true,
		Members: members,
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

func (h *CommunityGRPCHandler) HandleCommunityProposal(ctx context.Context, req *community.HandleCommunityProposalRequest) (*community.HandleCommunityProposalResponse, error) {
	err := h.communityRepository.HandleCommunityProposal(ctx, req.CommunityId, req.Accepted)
	if err != nil {
		return &community.HandleCommunityProposalResponse{}, err
	}

	return &community.HandleCommunityProposalResponse{
		Status: true,
	}, nil
}

func (h *CommunityGRPCHandler) CreateCommunityCategory(ctx context.Context, req *community.CreateCommunityCategoryRequest) (*community.CreateCommunityCategoryResponse, error) {
	cat := entities.CommunityCategory{
		CategoryName: req.CategoryName,
	}

	err := h.communityRepository.CreateCommunityCategory(ctx, cat)
	if err != nil {
		return &community.CreateCommunityCategoryResponse{}, err
	}

	return &community.CreateCommunityCategoryResponse{
		Status: true,
	}, nil
}

func (h *CommunityGRPCHandler) UpdateCommunityCategory(ctx context.Context, req *community.UpdateCommunityCategoryRequest) (*community.UpdateCommunityCategoryResponse, error) {
	err := h.communityRepository.UpdateCommunityCategory(ctx, int(req.CategoryId), req.CategoryName)
	if err != nil {
		return &community.UpdateCommunityCategoryResponse{}, err
	}

	return &community.UpdateCommunityCategoryResponse{
		Status: true,
	}, nil
}

func (h *CommunityGRPCHandler) DeleteCommunityCategory(ctx context.Context, req *community.DeleteCommunityCategoryRequest) (*community.DeleteCommunityCategoryResponse, error) {
	err := h.communityRepository.DeleteCommunityCategory(ctx, int(req.CategoryId))
	if err != nil {
		return &community.DeleteCommunityCategoryResponse{}, err
	}

	return &community.DeleteCommunityCategoryResponse{
		Status: true,
	}, nil
}

func (h *CommunityGRPCHandler) GetCommunityCategory(ctx context.Context, req *community.GetCommunityCategoryRequest) (*community.GetCommunityCategoryResponse, error) {
	cc, err := h.communityRepository.GetAllCategories(ctx)
	if err != nil {
		return &community.GetCommunityCategoryResponse{}, err
	}

	resp := make([]*community.CommunityCategory, 0)

	for _, cat := range cc {
		resp = append(resp, &community.CommunityCategory{
			CategoryId:   int64(cat.CategoryId),
			CategoryName: cat.CategoryName,
		})
	}

	return &community.GetCommunityCategoryResponse{
		Status:     true,
		Categories: resp,
	}, nil
}
