package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/community"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/gin-gonic/gin"
)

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

func (h *CommunityHandler) CreateCommunity(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.CreateCommunityRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.CreateCommunityRequest{
		CommunityName: req.CommunityName,
		Description:   req.Description,
		Icon:          req.Icon,
		IconType:      req.IconType,
		Category:      req.Category,
		Banner:        req.Banner,
		BannerType:    req.BannerType,
		Rules:         req.Rules,
		UserId:        userId.(string),
	}

	resp, err := h.client.CreateCommunity(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *CommunityHandler) GetCommunities(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.GetCommunitiesRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.GetCommunitiesRequest{
		ByUser:         req.ByUser,
		UserId:         userId.(string),
		ByCategories:   req.ByCategories,
		Categories:     req.Categories,
		ByTitle:        req.ByTitle,
		Title:          req.Title,
		Page:           int64(req.Page),
		Limit:          int64(req.Limit),
		UserFilterType: req.UserFilterType,
		ByPage:         req.ByPage,
	}

	resp, err := h.client.GetCommunities(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *CommunityHandler) GetCommunityById(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.GetCommunityByIdRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.GetCommunityByIdRequest{
		CommunityId: req.CommunityId,
		UserId:      userId.(string),
	}

	resp, err := h.client.GetCommunityById(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// RequestJoinCommunity godoc
// @Summary Request to join a community
// @Description Send a request to join a specific community
// @Tags community
// @Accept json
// @Produce json
// @Param request body entities.RequestJoinCommunityRequest true "Request join community data"
// @Success 200 {object} map[string]interface{} "Success response with join request data"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid data"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user id not found"
// @Failure 500 {object} map[string]interface{} "Internal server error - community service failure"
// @Security BearerAuth
// @Router /api/community/request-join [post]
func (h *CommunityHandler) RequestJoinCommunity(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.RequestJoinCommunityRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.RequestJoinCommunityRequest{
		CommunityId: req.CommunityId,
		UserId:      userId.(string),
	}

	resp, err := h.client.RequestJoinCommunity(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// UpdateJoinRequest godoc
// @Summary Update a join request status
// @Description Accept or reject a user's request to join a community
// @Tags community
// @Accept json
// @Produce json
// @Param request body entities.UpdateJoinRequestRequest true "Update join request data"
// @Success 200 {object} map[string]interface{} "Success response with updated request data"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid data"
// @Failure 500 {object} map[string]interface{} "Internal server error - user or community service failure"
// @Security BearerAuth
// @Router /api/community/update-join [patch]
func (h *CommunityHandler) UpdateJoinRequest(c *gin.Context) {
	var req entities.UpdateJoinRequestRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	respU, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
		Username: req.Username,
	})
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	reqP := &community.UpdateJoinRequestRequest{
		CommunityId: req.CommunityId,
		UserId:      respU.User.UserID,
		Accepted:    req.Accepted,
	}

	resp, err := h.client.UpdateJoinRequest(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *CommunityHandler) UpdateMemberRole(c *gin.Context) {
	var req entities.UpdateMemberRoleRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	respU, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
		Username: req.MemberName,
	})
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	reqP := &community.UpdateMemberRoleRequest{
		CommunityId: req.CommunityId,
		MemberId:    respU.User.UserID,
		Promoted:    req.Promoted,
	}

	resp, err := h.client.UpdateMemberRole(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *CommunityHandler) HandleCommunityProposal(c *gin.Context) {
	var req entities.HandleCommunityProposalRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.HandleCommunityProposalRequest{
		CommunityId: req.CommunityId,
		Accepted:    req.Accepted,
	}

	resp, err := h.client.HandleCommunityProposal(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *CommunityHandler) GetCommunityMember(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.GetCommunityMemberRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.GetCommunityMemberRequest{
		CommunityId: req.CommunityId,
		UserId:      userId.(string),
		Page:        int64(req.Page),
		Limit:       int64(req.Limit),
	}

	resp, err := h.client.GetCommunityMember(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	if len(resp.Members) <= 0 {
		c.JSON(http.StatusOK, gin.H{"data": &user.GetAllUserProfilesResponse{
			Status:       true,
			UserProfiles: []*user.UserProfile{},
		}})
		return
	}

	memberIds := make([]string, 0)
	for _, d := range resp.Members {
		memberIds = append(memberIds, d.UserId)
	}

	reqU := &user.GetAllUserProfilesRequest{
		BySearch:                 req.BySearch,
		Query:                    req.Query,
		ByProvidedIds:            true,
		UserIds:                  memberIds,
		HasLimit:                 false,
		Limit:                    0,
		OrderDescBy:              "",
		OrderAscBy:               "",
		ByPage:                   false,
		Page:                     0,
		IncludeUser:              true,
		UserId:                   userId.(string),
		IncludeNotAllowedUserIds: true,
	}

	respU, err := h.userClient.GetAllUserProfiles(context.Background(), reqU)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	memberMap := make(map[string]string)
	for _, d := range resp.Members {
		memberMap[d.UserId] = d.Role
	}

	members := make([]entities.Member, 0)

	for _, u := range respU.UserProfiles {
		us, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
			Username: u.Username,
		})
		if err != nil {
			continue
		}

		members = append(members, entities.Member{
			UserProfile: entities.UserProfile{
				Name:           u.Name,
				Username:       u.Username,
				ProfilePicture: u.ProfilePicture,
				IsVerified:     u.IsVerified,
				IsBlocked:      u.IsBlocked,
				IsPrivate:      u.IsPrivate,
			},
			Role: memberMap[us.User.UserID],
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": members})
}

func (h *CommunityHandler) GetCommunityModerator(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.GetCommunityMemberRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.GetCommunityModeratorRequest{
		CommunityId: req.CommunityId,
		UserId:      userId.(string),
		Page:        int64(req.Page),
		Limit:       int64(req.Limit),
	}

	resp, err := h.client.GetCommunityModerator(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	if len(resp.Members) <= 0 {
		c.JSON(http.StatusOK, gin.H{"data": &user.GetAllUserProfilesResponse{
			Status:       true,
			UserProfiles: []*user.UserProfile{},
		}})
		return
	}

	memberIds := make([]string, 0)
	for _, d := range resp.Members {
		memberIds = append(memberIds, d.UserId)
	}

	reqU := &user.GetAllUserProfilesRequest{
		BySearch:                 req.BySearch,
		Query:                    req.Query,
		ByProvidedIds:            true,
		UserIds:                  memberIds,
		HasLimit:                 false,
		Limit:                    0,
		OrderDescBy:              "",
		OrderAscBy:               "",
		ByPage:                   false,
		Page:                     0,
		IncludeUser:              true,
		UserId:                   userId.(string),
		IncludeNotAllowedUserIds: true,
	}

	respU, err := h.userClient.GetAllUserProfiles(context.Background(), reqU)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	memberMap := make(map[string]string)
	for _, d := range resp.Members {
		memberMap[d.UserId] = d.Role
	}

	members := make([]entities.Member, 0)

	for _, u := range respU.UserProfiles {
		us, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
			Username: u.Username,
		})
		if err != nil {
			continue
		}

		members = append(members, entities.Member{
			UserProfile: entities.UserProfile{
				Name:           u.Name,
				Username:       u.Username,
				ProfilePicture: u.ProfilePicture,
				IsVerified:     u.IsVerified,
				IsBlocked:      u.IsBlocked,
				IsPrivate:      u.IsPrivate,
			},
			Role: memberMap[us.User.UserID],
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": members})
}

func (h *CommunityHandler) GetCommunityPending(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.GetCommunityPendingRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.GetCommunityPendingRequest{
		CommunityId: req.CommunityId,
		UserId:      userId.(string),
		Page:        int64(req.Page),
		Limit:       int64(req.Limit),
	}

	resp, err := h.client.GetCommunityPending(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	if len(resp.Members) <= 0 {
		c.JSON(http.StatusOK, gin.H{"data": &user.GetAllUserProfilesResponse{
			Status:       true,
			UserProfiles: []*user.UserProfile{},
		}})
		return
	}

	memberIds := make([]string, 0)
	for _, d := range resp.Members {
		memberIds = append(memberIds, d.UserId)
	}

	reqU := &user.GetAllUserProfilesRequest{
		BySearch:                 false,
		Query:                    "",
		ByProvidedIds:            true,
		UserIds:                  memberIds,
		HasLimit:                 true,
		Limit:                    int64(req.Limit),
		OrderDescBy:              "",
		OrderAscBy:               "",
		ByPage:                   true,
		Page:                     int64(req.Page),
		IncludeUser:              true,
		UserId:                   userId.(string),
		IncludeNotAllowedUserIds: false,
	}

	respU, err := h.userClient.GetAllUserProfiles(context.Background(), reqU)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	memberMap := make(map[string]string)
	for _, d := range resp.Members {
		memberMap[d.UserId] = d.Role
	}

	members := make([]entities.Member, 0)

	for _, u := range respU.UserProfiles {
		us, err := h.userClient.GetUserByUsername(context.Background(), &user.GetUserByUsernameRequest{
			Username: u.Username,
		})
		if err != nil {
			continue
		}

		members = append(members, entities.Member{
			UserProfile: entities.UserProfile{
				Name:           u.Name,
				Username:       u.Username,
				ProfilePicture: u.ProfilePicture,
				IsVerified:     u.IsVerified,
				IsBlocked:      u.IsBlocked,
				IsPrivate:      u.IsPrivate,
			},
			Role: memberMap[us.User.UserID],
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": members})
}

func (h *CommunityHandler) GetCommunityProposals(c *gin.Context) {
	var req entities.GetCommunityProposalsRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.GetCommunityProposalsRequest{
		Page:  int64(req.Page),
		Limit: int64(req.Limit),
	}

	resp, err := h.client.GetCommunityProposals(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *CommunityHandler) GetCommunityCategories(c *gin.Context) {
	resp, err := h.client.GetCommunityCategory(context.Background(), &community.GetCommunityCategoryRequest{})
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
