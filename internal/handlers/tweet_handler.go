package handlers

import (
	"net/http"
	"strconv"

	"twitter-go/internal/models"
	"twitter-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type TweetRequest struct {
	Content string `json:"content"`
}

func CreateTweet(c *gin.Context) {
	var req TweetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	userID := c.GetInt("user_id")

	tweet := models.Tweet{
		UserID:  userID,
		Content: req.Content,
	}

	err := repository.CreateTweet(&tweet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create tweet"})
		return
	}

	c.JSON(http.StatusCreated, tweet)
}

func GetAllTweets(c *gin.Context) {
	tweets, err := repository.GetAllTweets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tweets"})
		return
	}

	c.JSON(http.StatusOK, tweets)
}

func DeleteTweet(c *gin.Context) {
	tweetID, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	err := repository.DeleteTweet(tweetID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tweet deleted"})
}

func GetFeed(c *gin.Context) {
	userID := c.GetInt("user_id")

	tweets, err := repository.GetFeed(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Feed fetch failed",
		})
		return
	}

	c.JSON(http.StatusOK, tweets)
}