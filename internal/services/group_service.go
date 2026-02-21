package services

import (
	"expense-tracker-api/internal/database"
)

type Group struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func CreateGroup(g Group) (int64, error) {
	result, err := database.DB.Exec("INSERT INTO groups (name) VALUES (?)", g.Name)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func AddMemberToGroup(groupID, userID int) error {
	_, err := database.DB.Exec("INSERT INTO group_members (group_id, user_id) VALUES (?, ?)", groupID, userID)
	return err
}

func GetGroups() ([]Group, error) {
	rows, err := database.DB.Query("SELECT id, name FROM groups")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []Group{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, nil
}
