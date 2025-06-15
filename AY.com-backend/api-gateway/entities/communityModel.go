package entities

type CreateCommunityRequest struct {
	CommunityName string   `json:"communityName"`
	Description   string   `json:"description"`
	Icon          []byte   `json:"icon"`
	IconType      string   `json:"iconType"`
	Category      []string `json:"category"`
	Banner        []byte   `json:"banner"`
	BannerType    string   `json:"bannerType"`
	Rules         []string `json:"rules"`
}

type GetCommunitiesRequest struct {
	ByUser         bool     `json:"byUser"`
	ByCategories   bool     `json:"byCategories"`
	Categories     []string `json:"categories"`
	ByTitle        bool     `json:"byTitle"`
	Title          string   `json:"title"`
	UserFilterType string   `json:"userFilterType"`
	Page           int      `json:"page"`
	Limit          int      `json:"limit"`
	ByPage         bool     `json:"byPage"`
}

type GetCommunityByIdRequest struct {
	CommunityId string `json:"communityId"`
}

type RequestJoinCommunityRequest struct {
	CommunityId string `json:"communityId"`
}

type UpdateJoinRequestRequest struct {
	CommunityId string `json:"communityId"`
	Username    string `json:"username"`
	Accepted    bool   `json:"accepted"`
}

type UpdateMemberRoleRequest struct {
	CommunityId string `json:"communityId"`
	MemberName  string `json:"memberName"`
	Promoted    bool   `json:"promoted"`
}

type HandleCommunityProposalRequest struct {
	CommunityId string `json:"communityId"`
	Accepted    bool   `json:"accepted"`
}

type GetCommunityMemberRequest struct {
	CommunityId string `json:"communityId"`
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
	BySearch    bool   `json:"bySearch"`
	Query       string `json:"query"`
}

type GetCommunityModeratorRequest struct {
	CommunityId string `json:"communityId"`
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
	BySearch    bool   `json:"bySearch"`
	Query       string `json:"query"`
}

type GetCommunityPendingRequest struct {
	CommunityId string `json:"communityId"`
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
}

type GetCommunityProposalsRequest struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type Member struct {
	UserProfile UserProfile `json:"userProfile"`
	Role        string      `json:"role"`
}

type GetCommunityMemberResponse struct {
	Members Member `json:"members"`
}
