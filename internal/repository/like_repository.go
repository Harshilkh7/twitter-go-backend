package repository

import "twitter-go/config"

func LikeTweet(userID, tweetID int) error {
	query := `
		INSERT INTO likes (user_id, tweet_id)
		VALUES ($1, $2)
	`

	_, err := config.DB.Exec(query, userID, tweetID)
	return err
}