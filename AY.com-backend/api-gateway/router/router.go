package router

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/handler"
	"github.com/gin-gonic/gin"
)

type Router struct {
	route        *gin.Engine
	authHandler  *handler.AuthHandler
	userHandler  *handler.UserHandler
	tweetHandler *handler.TweetHandler
	chatHandler  *handler.ChatHandler
}

func NewRouter(
	r *gin.Engine,
	userHandler *handler.UserHandler,
	authHandler *handler.AuthHandler,
	tweetHandler *handler.TweetHandler,
	chatHandler *handler.ChatHandler,
) *Router {
	return &Router{
		route:        r,
		authHandler:  authHandler,
		userHandler:  userHandler,
		tweetHandler: tweetHandler,
		chatHandler:  chatHandler,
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
			user.POST("/google-login", r.userHandler.UpdateGoogleUser)
			user.GET("/get-user-profile/:username", r.UserAuthorized((context.Background())), r.userHandler.GetUserProfile)
			user.POST("/follow-user", r.UserAuthorized(context.Background()), r.userHandler.FollowUser)
			user.GET("/get-user-profiles", r.UserAuthorized(context.Background()), r.userHandler.GetAllUserProfiles)
		}
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.authHandler.RegisterUser)
			auth.POST("/login", r.authHandler.LoginUser)
			auth.POST("/send-otp", r.authHandler.SendOTP)
			auth.POST("/google/login", r.authHandler.GoogleSignIn)
			auth.POST("/refresh", r.authHandler.Refresh)
			auth.POST("/logout", r.authHandler.Logout)
		}
		tweet := api.Group("/tweet")
		{
			tweet.POST("/get-tweets", r.UserAuthorized(context.Background()), r.tweetHandler.GetTweets)
			tweet.POST("/create-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.CreateTweet)
			tweet.POST("/retweet", r.UserAuthorized(context.Background()), r.tweetHandler.Retweet)
			tweet.POST("/view-tweet", r.tweetHandler.GetTweetByID)
			tweet.POST("/like-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.LikeTweet)
			tweet.POST("/bookmark-tweet", r.UserAuthorized(context.Background()), r.tweetHandler.BookmarkTweet)
		}
		chat := api.Group("/chat")
		{
			chat.GET("/get-chatrooms", r.UserAuthorized(context.Background()), r.chatHandler.GetChatroomsByUser)
			chat.POST("/create-chatroom/private", r.UserAuthorized(context.Background()), r.chatHandler.CreateChatroomPrivate)
			chat.POST("/create-chatroom/group", r.UserAuthorized(context.Background()), r.chatHandler.CreateChatroomGroup)
			chat.GET("/get-chatroom-history/:chatroomId", r.UserAuthorized(context.Background()), r.chatHandler.GetChatroomHistory)
			chat.POST("/send-message", r.UserAuthorized(context.Background()), r.chatHandler.SendMessage)
		}
	}
}
