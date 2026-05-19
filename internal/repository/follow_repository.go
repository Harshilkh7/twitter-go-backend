package repository

import "twitter-go/config"

func FollowUser(followerID, followingID int) error {
	query := `
		INSERT INTO follows (follower_id, following_id)
		VALUES ($1, $2)
	`

	_, err := config.DB.Exec(query, followerID, followingID)
	return err
}