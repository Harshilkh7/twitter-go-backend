package repository

import (
	"twitter-go/config"
	"twitter-go/internal/models"
)

func CreateUser(user *models.User) error {
	query := `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	return config.DB.QueryRow(
		query,
		user.Username,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID)
}

func GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}

	query := `
		SELECT id, username, email, password_hash
		FROM users
		WHERE email=$1
	`

	err := config.DB.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}