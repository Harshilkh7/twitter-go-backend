package handlers

import (
	"net/http"
	"strconv"

	"twitter-go/internal/repository"

	"github.com/gin-gonic/gin"
)

func LikeTweet(c *gin.Context) {
	tweetID, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	err := repository.LikeTweet(userID, tweetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Like failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tweet liked",
	})
}