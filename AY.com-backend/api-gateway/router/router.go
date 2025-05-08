package router

import (
	"github.com/RyeT7/WEB-RU-242/handler"
	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine, userHandler *handler.UserHandler, authHandler *handler.AuthHandler, tweetHandler *handler.TweetHandler) {
	api := r.Group("api")
	{
		user := api.Group("/user")
		{
			user.POST("/get-user", userHandler.GetUser)
			user.POST("/check-email", userHandler.CheckEmail)
			user.POST("/check-username", userHandler.CheckUsername)
			user.GET("/security-questions", userHandler.GetSecurityQuestions)
			user.POST("/google-login", userHandler.UpdateGoogleUser)
		}
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.RegisterUser)
			auth.POST("/login", authHandler.LoginUser)
			auth.POST("/send-otp", authHandler.SendOTP)
			auth.POST("/google/login", authHandler.GoogleSignIn)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)
		}
		tweet := api.Group("/tweet")
		{
			tweet.POST("/get-tweets", tweetHandler.GetTweets)
			tweet.POST("/create-tweet", tweetHandler.CreateTweet)
			tweet.POST("/retweet", tweetHandler.Retweet)
			tweet.POST("/view-tweet", tweetHandler.GetTweetByID)
		}
	}
}
