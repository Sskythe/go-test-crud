package repository

import (
	"database/sql"
	"errors"
	"myapp/database"
	"myapp/models"
)

// CreateUser inserts a new user into the database
func CreateUser(user *models.User) error {
	db := database.GetDB()
	query := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
	result, err := db.Exec(query, user.Name, user.Email, user.Age)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = int(id)
	return nil
}

// GetUserByID retrieves a user by their ID
func GetUserByID(id int) (*models.User, error) {
	db := database.GetDB()
	user := &models.User{}
	query := "SELECT id, name, email, age FROM users WHERE id = ?"
	err := db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

// GetUserByName retrieves a user by their name
func GetUserByName(name string) (*models.User, error) {
	db := database.GetDB()
	user := &models.User{}
	query := "SELECT id, name, email, age FROM users WHERE name = ?"
	err := db.QueryRow(query, name).Scan(&user.ID, &user.Name, &user.Email, &user.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

// GetAllUsers retrieves all users from the database
func GetAllUsers() ([]models.User, error) {
	db := database.GetDB()
	query := "SELECT id, name, email, age FROM users"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// UpdateUser updates an existing user in the database
func UpdateUser(id int, user *models.User) error {
	db := database.GetDB()
	query := "UPDATE users SET name = ?, email = ?, age = ? WHERE id = ?"
	result, err := db.Exec(query, user.Name, user.Email, user.Age, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	user.ID = id
	return nil
}

// DeleteUser removes a user from the database
func DeleteUser(id int) error {
	db := database.GetDB()
	query := "DELETE FROM users WHERE id = ?"
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}
