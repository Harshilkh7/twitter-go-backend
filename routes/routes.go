package routes

import (
	"twitter-go/internal/handlers"
	"twitter-go/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	r.POST("/auth/signup", handlers.Signup)
	r.POST("/auth/login", handlers.Login)

	r.GET("/tweets", handlers.GetAllTweets)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.POST("/tweets", handlers.CreateTweet)
	protected.DELETE("/tweets/:id", handlers.DeleteTweet)

	protected.POST("/follow/:id", handlers.FollowUser)
	protected.POST("/tweets/:id/like", handlers.LikeTweet)
	protected.GET("/feed", handlers.GetFeed)

	return r
}