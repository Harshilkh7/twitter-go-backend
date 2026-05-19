package handlers

import (
	"net/http"
	"strconv"

	"twitter-go/internal/repository"

	"github.com/gin-gonic/gin"
)

func FollowUser(c *gin.Context) {
	followingID, _ := strconv.Atoi(c.Param("id"))
	followerID := c.GetInt("user_id")

	if followerID == followingID {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cannot follow yourself",
		})
		return
	}

	err := repository.FollowUser(followerID, followingID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Follow failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Followed successfully",
	})
}