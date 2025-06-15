package clients

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/pb/community"
	"github.com/RyeT7/WEB-RU-242/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CommunityServiceClient struct {
	client community.CommunityServiceClient
	conn   *grpc.ClientConn
}

func NewCommunityServiceClient() (*CommunityServiceClient, error) {
	communityServiceAddr, err := util.Getenv("COMMUNITY_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(communityServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := community.NewCommunityServiceClient(conn)

	return &CommunityServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *CommunityServiceClient) CreateCommunity(ctx context.Context, req *community.CreateCommunityRequest) (*community.CreateCommunityResponse, error) {
	return c.client.CreateCommunity(ctx, req)
}

func (c *CommunityServiceClient) GetCommunities(ctx context.Context, req *community.GetCommunitiesRequest) (*community.GetCommunitiesResponse, error) {
	return c.client.GetCommunities(ctx, req)
}

func (c *CommunityServiceClient) GetCommunityById(ctx context.Context, req *community.GetCommunityByIdRequest) (*community.GetCommunityByIdResponse, error) {
	return c.client.GetCommunityById(ctx, req)
}

func (c *CommunityServiceClient) RequestJoinCommunity(ctx context.Context, req *community.RequestJoinCommunityRequest) (*community.RequestJoinCommunityResponse, error) {
	return c.client.RequestJoinCommunity(ctx, req)
}

func (c *CommunityServiceClient) UpdateJoinRequest(ctx context.Context, req *community.UpdateJoinRequestRequest) (*community.UpdateJoinRequestResponse, error) {
	return c.client.UpdateJoinRequest(ctx, req)
}

func (c *CommunityServiceClient) UpdateMemberRole(ctx context.Context, req *community.UpdateMemberRoleRequest) (*community.UpdateMemberRoleResponse, error) {
	return c.client.UpdateMemberRole(ctx, req)
}

func (c *CommunityServiceClient) HandleCommunityProposal(ctx context.Context, req *community.HandleCommunityProposalRequest) (*community.HandleCommunityProposalResponse, error) {
	return c.client.HandleCommunityProposal(ctx, req)
}

func (c *CommunityServiceClient) GetCommunityMember(ctx context.Context, req *community.GetCommunityMemberRequest) (*community.GetCommunityMemberResponse, error) {
	return c.client.GetCommunityMember(ctx, req)
}

func (c *CommunityServiceClient) GetCommunityModerator(ctx context.Context, req *community.GetCommunityModeratorRequest) (*community.GetCommunityModeratorResponse, error) {
	return c.client.GetCommunityModerator(ctx, req)
}

func (c *CommunityServiceClient) GetCommunityPending(ctx context.Context, req *community.GetCommunityPendingRequest) (*community.GetCommunityPendingResponse, error) {
	return c.client.GetCommunityPending(ctx, req)
}

func (c *CommunityServiceClient) GetCommunityProposals(ctx context.Context, req *community.GetCommunityProposalsRequest) (*community.GetCommunityProposalsResponse, error) {
	return c.client.GetCommunityProposals(ctx, req)
}

func (c *CommunityServiceClient) GetCommunityCategory(ctx context.Context, req *community.GetCommunityCategoryRequest) (*community.GetCommunityCategoryResponse, error) {
	return c.client.GetCommunityCategory(ctx, req)
}
