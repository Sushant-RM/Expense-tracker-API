package services

import (
	"errors"
	"sort"

	"expense-tracker-api/internal/database"
	"expense-tracker-api/internal/models"
)

func CreateGroup(g models.Group) (int64, error) {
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

func GetGroups() ([]models.Group, error) {
	rows, err := database.DB.Query("SELECT id, name FROM groups")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []models.Group{}
	for rows.Next() {
		var g models.Group
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, nil
}

// GroupExists checks whether a group with the given ID exists.
func GroupExists(groupID int) (bool, error) {
	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM groups WHERE id = ?", groupID).Scan(&count)
	return count > 0, err
}

// GetGroupBalances returns the net balance (in dollars) per user for a group.
// Positive balance = user is owed money; Negative = user owes money.
func GetGroupBalances(groupID int) ([]models.UserBalance, error) {
	// Verify the group exists before running aggregation queries
	exists, err := GroupExists(groupID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("group not found")
	}

	balances := make(map[string]int64) // all values in cents

	// credited: total paid by each user
	paidRows, err := database.DB.Query(`
		SELECT u.name, SUM(e.amount)
		FROM expenses e
		JOIN users u ON e.payer_id = u.id
		WHERE e.group_id = ?
		GROUP BY u.name`, groupID)
	if err != nil {
		return nil, err
	}
	defer paidRows.Close()
	for paidRows.Next() {
		var name string
		var cents int64
		paidRows.Scan(&name, &cents)
		balances[name] += cents
	}

	// debited: total owed by each user via splits
	shareRows, err := database.DB.Query(`
		SELECT u.name, SUM(es.amount)
		FROM expense_splits es
		JOIN expenses e ON es.expense_id = e.id
		JOIN users u ON es.user_id = u.id
		WHERE e.group_id = ?
		GROUP BY u.name`, groupID)
	if err != nil {
		return nil, err
	}
	defer shareRows.Close()
	for shareRows.Next() {
		var name string
		var cents int64
		shareRows.Scan(&name, &cents)
		balances[name] -= cents
	}

	// Convert to slice and sort deterministically: creditors first, then by name
	result := make([]models.UserBalance, 0, len(balances))
	for name, cents := range balances {
		result = append(result, models.UserBalance{
			UserName: name,
			Balance:  float64(cents) / 100.0,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Balance != result[j].Balance {
			return result[i].Balance > result[j].Balance // creditors first
		}
		return result[i].UserName < result[j].UserName
	})

	return result, nil
}
