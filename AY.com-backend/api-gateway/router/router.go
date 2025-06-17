package router

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/handler"
	"github.com/gin-gonic/gin"
	sf "github.com/swaggo/files"
	ginswag "github.com/swaggo/gin-swagger"
)

type Router struct {
	route            *gin.Engine
	authHandler      *handler.AuthHandler
	userHandler      *handler.UserHandler
	tweetHandler     *handler.TweetHandler
	chatHandler      *handler.ChatHandler
	communityHandler *handler.CommunityHandler
}

func NewRouter(
	r *gin.Engine,
	userHandler *handler.UserHandler,
	authHandler *handler.AuthHandler,
	tweetHandler *handler.TweetHandler,
	chatHandler *handler.ChatHandler,
	communityHandler *handler.CommunityHandler,
) *Router {
	return &Router{
		route:            r,
		authHandler:      authHandler,
		userHandler:      userHandler,
		tweetHandler:     tweetHandler,
		chatHandler:      chatHandler,
		communityHandler: communityHandler,
	}
}

func (r *Router) InitRouter() {
	api := r.route.Group("api")
	{
		user := api.Group("/user")
		{
			user.POST("/get-user", r.UserAuthorized(context.Background()), r.userHandler.GetUser)
			user.POST("/check-email", r.userHandler.CheckEmail)
			user.POST("/check-username", r.userHandler.CheckUsername)
			user.GET("/security-questions", r.userHandler.GetSecurityQuestions)
			user.POST("/get-security-question", r.userHandler.GetSecurityQuestionByEmail)
			user.POST("/update-password", r.userHandler.UpdatePasswordByEmail)
			user.POST("/google-login", r.userHandler.UpdateGoogleUser)
			user.GET("/get-user-profile/:username", r.UserAuthorized((context.Background())), r.userHandler.GetUserProfile)
			user.POST("/follow-user", r.UserAuthorized(context.Background()), r.userHandler.FollowUser)
			user.POST("/get-user-profiles", r.UserAuthorized(context.Background()), r.userHandler.GetAllUserProfiles)
			user.POST("/request-premium", r.UserAuthorized(context.Background()), r.userHandler.CreatePremiumRequest)
			user.GET("/premium-status", r.UserAuthorized(context.Background()), r.userHandler.GetUserPremiumStatus)
			user.GET("/premium-requests", r.AdminAuthorized(context.Background()), r.userHandler.GetAllPendingPremiumRequests)
			user.POST("/approve-premium", r.AdminAuthorized(context.Background()), r.userHandler.ApprovePremiumRequest)
			user.POST("/reject-premium", r.AdminAuthorized(context.Background()), r.userHandler.RejectPremiumRequest)
		}
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.authHandler.RegisterUser)
			auth.POST("/login", r.authHandler.LoginUser)
			auth.POST("/send-otp", r.authHandler.SendOTP)
			auth.POST("/google/login", r.authHandler.GoogleSignIn)
			auth.POST("/refresh", r.authHandler.Refresh)
			auth.POST("/logout", r.authHandler.Logout)
			auth.GET("/get-user-role", r.authHandler.AccessTokenToRole)
		}
		tweet := api.Group("/tweet")
		{
			tweet.POST("/get-tweets", r.UserAuthorized(context.Background()), r.tweetHandler.GetTweets)
			tweet.POST("/create-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.CreateTweet)
			tweet.POST("/retweet", r.UserAuthorized(context.Background()), r.tweetHandler.Retweet)
			tweet.POST("/view-tweet", r.tweetHandler.GetTweetByID)
			tweet.POST("/like-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.LikeTweet)
			tweet.POST("/bookmark-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.BookmarkTweet)
			tweet.DELETE("/delete-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.DeleteTweet)
			tweet.POST("/get-hashtags", r.UserAuthorized(context.Background()), r.tweetHandler.GetHashtags)
		}
		chat := api.Group("/chat")
		{
			chat.GET("/get-chatrooms", r.UserAuthorized(context.Background()), r.chatHandler.GetChatroomsByUser)
			chat.POST("/create-chatroom/private", r.UserAuthorized(context.Background()), r.chatHandler.CreateChatroomPrivate)
			chat.POST("/create-chatroom/group", r.UserAuthorized(context.Background()), r.chatHandler.CreateChatroomGroup)
			chat.GET("/get-chatroom-history/:chatroomId", r.UserAuthorized(context.Background()), r.chatHandler.GetChatroomHistory)
			chat.POST("/send-message", r.UserAuthorized(context.Background()), r.chatHandler.SendMessage)
			chat.POST("/add-member", r.UserAuthorized(context.Background()), r.chatHandler.AddMemberToGroup)
			chat.POST("/remove-member", r.UserAuthorized(context.Background()), r.chatHandler.RemoveMemberFromGroup)
			chat.POST("/unsend-message", r.UserAuthorized(context.Background()), r.chatHandler.UnsendMessage)
			chat.DELETE("/delete-history", r.UserAuthorized(context.Background()), r.chatHandler.DeleteChatHistory)
			chat.GET("/get-chatroom-members/:chatroomId", r.UserAuthorized(context.Background()), r.chatHandler.GetChatroomMembers)
			chat.GET("/get-available-users/:chatroomId", r.UserAuthorized(context.Background()), r.chatHandler.GetAvailableUsers)
		}
		community := api.Group("/community")
		{
			community.POST("/get-communities", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunities)
			community.POST("/get-community-by-id", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunityById)
			community.POST("/create-community", r.UserAuthorized(context.Background()), r.communityHandler.CreateCommunity)
			community.POST("/request-join", r.UserAuthorized(context.Background()), r.communityHandler.RequestJoinCommunity)
			community.PATCH("/update-join", r.UserAuthorized(context.Background()), r.communityHandler.UpdateJoinRequest)
			community.PATCH("/update-role", r.UserAuthorized(context.Background()), r.communityHandler.UpdateMemberRole)
			community.PATCH("/handle-community-proposal", r.UserAuthorized(context.Background()), r.communityHandler.HandleCommunityProposal)
			community.POST("/get-community-members", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunityMember)
			community.POST("/get-community-moderator", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunityModerator)
			community.POST("/get-community-pending", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunityPending)
			community.POST("/get-community-proposals", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunityProposals)
			community.GET("/get-community-categories", r.UserAuthorized(context.Background()), r.communityHandler.GetCommunityCategories)
		}
		swagger := api.Group("/swagger")
		{
			swagger.GET("/*any", ginswag.WrapHandler(sf.Handler))
		}
	}
}
