package services

import (
	"expense-tracker-api/internal/database"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

func CreateUser(u User) (int64, error) {
	result, err := database.DB.Exec("INSERT INTO users (name, email) VALUES (?, ?)", u.Name, u.Email)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetAllUsers() ([]User, error) {
	rows, err := database.DB.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func UpdateUser(u User) error {
	_, err := database.DB.Exec("UPDATE users SET name = ?, email = ? WHERE id = ?", u.Name, u.Email, u.ID)
	return err
}
