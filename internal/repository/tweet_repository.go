package repository

import (
	"twitter-go/config"
	"twitter-go/internal/models"
)

func CreateTweet(tweet *models.Tweet) error {
	query := `
		INSERT INTO tweets (user_id, content)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	return config.DB.QueryRow(
		query,
		tweet.UserID,
		tweet.Content,
	).Scan(&tweet.ID, &tweet.CreatedAt)
}

func GetAllTweets() ([]models.Tweet, error) {
	query := `
		SELECT id, user_id, content, created_at
		FROM tweets
		ORDER BY created_at DESC
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tweets []models.Tweet

	for rows.Next() {
		var tweet models.Tweet

		rows.Scan(
			&tweet.ID,
			&tweet.UserID,
			&tweet.Content,
			&tweet.CreatedAt,
		)

		tweets = append(tweets, tweet)
	}

	return tweets, nil
}

func DeleteTweet(tweetID int, userID int) error {
	query := `
		DELETE FROM tweets
		WHERE id=$1 AND user_id=$2
	`

	_, err := config.DB.Exec(query, tweetID, userID)
	return err
}

func GetFeed(userID int) ([]models.Tweet, error) {
	query := `
		SELECT id, user_id, content, created_at
		FROM tweets
		WHERE user_id IN (
			SELECT following_id
			FROM follows
			WHERE follower_id = $1
		)
		ORDER BY created_at DESC
	`

	rows, err := config.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tweets []models.Tweet

	for rows.Next() {
		var tweet models.Tweet

		rows.Scan(
			&tweet.ID,
			&tweet.UserID,
			&tweet.Content,
			&tweet.CreatedAt,
		)

		tweets = append(tweets, tweet)
	}

	return tweets, nil
}