package repository

import (
	"alumni/database"
	"alumni/app/models"
	"database/sql"
)

func GetUserByUsername(username string) (models.User, error) {
	var user models.User
	row := database.DB.QueryRow(
		"SELECT id, username, email, password_hash, role FROM users WHERE username=$1",
		username,
	)
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Role)
	if err == sql.ErrNoRows {
		return user, nil // biar bisa dicek di service
	}
	return user, err
}

func GetUserByID(id int) (*models.User, error) {
    var u models.User
    err := database.DB.QueryRow(
        `SELECT id, username, email, password_hash FROM users WHERE id=$1`, id,
    ).Scan(&u.ID, &u.Username, &u.Email, &u.Password)

    if err != nil {
        return nil, err
    }
    return &u, nil
}

func CreateUser(user *models.User) error {
	query := `
		INSERT INTO users (username, email, password, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id
	`

	return database.DB.QueryRow(
		query,
		user.Username,
		user.Email,
		user.Password,
		user.Role,
	).Scan(&user.ID)
}
