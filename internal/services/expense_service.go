package services

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"expense-tracker-api/internal/database"
	"expense-tracker-api/internal/models"
)

func GetAllExpenses() ([]models.Expense, error) {
	rows, err := database.DB.Query("SELECT id, group_id, payer_id, amount, description, date FROM expenses")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	expenses := []models.Expense{}
	for rows.Next() {
		var e models.Expense
		var amountCents int64
		if err := rows.Scan(&e.ID, &e.GroupID, &e.PayerID, &amountCents, &e.Description, &e.Date); err != nil {
			return nil, err
		}
		e.Amount = float64(amountCents) / 100.0 // cents → dollars for response
		expenses = append(expenses, e)
	}
	return expenses, nil
}

// ValidateExpense checks:
// 1. Total expense amount is positive.
// 2. Payer is a group member.
// 3. All split users are group members.
// 4. All split amounts are non-negative.
// 5. Split amounts sum to the total expense amount.
func ValidateExpense(e models.Expense) error {
	// 1. Reject zero or negative total amounts
	if e.Amount <= 0 {
		return errors.New("expense amount must be greater than zero")
	}

	// 2. Check payer membership
	var payerCount int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?",
		e.GroupID, e.PayerID,
	).Scan(&payerCount)
	if err != nil {
		return err
	}
	if payerCount == 0 {
		return fmt.Errorf("payer (user_id=%d) is not a member of group %d", e.PayerID, e.GroupID)
	}

	// 3. Iterate splits for membership, non-negativity, and sum
	var splitSum float64
	for _, split := range e.Splits {
		// a. Reject negative split amounts
		if split.Amount < 0 {
			return fmt.Errorf("split amount for user_id=%d cannot be negative", split.UserID)
		}

		// b. Check membership
		var memberCount int
		err := database.DB.QueryRow(
			"SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?",
			e.GroupID, split.UserID,
		).Scan(&memberCount)
		if err != nil {
			return err
		}
		if memberCount == 0 {
			return fmt.Errorf("split user (user_id=%d) is not a member of group %d", split.UserID, e.GroupID)
		}
		splitSum += split.Amount
	}

	// 4. Check split amounts sum to expense total (allow 1 cent epsilon)
	if math.Abs(splitSum-e.Amount) > 0.01 {
		return fmt.Errorf("split amounts sum (%.2f) does not equal expense total (%.2f)", splitSum, e.Amount)
	}
	return nil
}

func CreateExpense(e models.Expense) (int64, error) {
	if err := ValidateExpense(e); err != nil {
		return 0, err
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	amountCents := int64(math.Round(e.Amount * 100))
	result, err := tx.Exec(
		"INSERT INTO expenses (group_id, payer_id, amount, description, date) VALUES (?, ?, ?, ?, ?)",
		e.GroupID, e.PayerID, amountCents, e.Description, e.Date,
	)
	if err != nil {
		return 0, err
	}

	expenseID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, split := range e.Splits {
		splitCents := int64(math.Round(split.Amount * 100))
		_, err := tx.Exec(
			"INSERT INTO expense_splits (expense_id, user_id, amount) VALUES (?, ?, ?)",
			expenseID, split.UserID, splitCents,
		)
		if err != nil {
			return 0, err
		}
	}

	return expenseID, tx.Commit()
}

func GetSettlements(groupID int) ([]models.Transaction, error) {
	// 1. Fetch total_paid per user (in cents) for the group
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

	balances := make(map[string]int64) // all values in cents
	for paidRows.Next() {
		var name string
		var amountCents int64
		paidRows.Scan(&name, &amountCents)
		balances[name] += amountCents
	}

	// 2. Fetch total_share per user (in cents) for the group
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
		var amountCents int64
		shareRows.Scan(&name, &amountCents)
		balances[name] -= amountCents
	}

	// 3. Separate into Debtors and Creditors
	type person struct {
		name         string
		balanceCents int64
	}
	debtors := []person{}
	creditors := []person{}

	for name, bal := range balances {
		if bal < -1 {
			debtors = append(debtors, person{name, bal})
		} else if bal > 1 {
			creditors = append(creditors, person{name, bal})
		}
	}

	// Sort to ensure deterministic and optimized output
	// Sort creditors: highest balance first, then name for stability
	sort.Slice(creditors, func(i, j int) bool {
		if creditors[i].balanceCents != creditors[j].balanceCents {
			return creditors[i].balanceCents > creditors[j].balanceCents
		}
		return creditors[i].name < creditors[j].name
	})

	// Sort debtors: largest debt (most negative) first, then name
	sort.Slice(debtors, func(i, j int) bool {
		if debtors[i].balanceCents != debtors[j].balanceCents {
			return debtors[i].balanceCents < debtors[j].balanceCents
		}
		return debtors[i].name < debtors[j].name
	})

	// 4. Greedy Settlement — all arithmetic in integer cents
	transactions := []models.Transaction{}
	i, j := 0, 0
	for i < len(debtors) && j < len(creditors) {
		debtor := &debtors[i]
		creditor := &creditors[j]

		settleCents := -debtor.balanceCents
		if creditor.balanceCents < settleCents {
			settleCents = creditor.balanceCents
		}

		transactions = append(transactions, models.Transaction{
			From:   debtor.name,
			To:     creditor.name,
			Amount: float64(settleCents) / 100.0, // cents → dollars for response
		})

		debtor.balanceCents += settleCents
		creditor.balanceCents -= settleCents

		if debtor.balanceCents >= -1 {
			i++
		}
		if creditor.balanceCents <= 1 {
			j++
		}
	}

	return transactions, nil
}
