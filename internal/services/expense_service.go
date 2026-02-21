package services

import (
	"expense-tracker-api/internal/database"
)

type Expense struct {
	ID          int            `json:"id"`
	GroupID     int            `json:"group_id"`
	PayerID     int            `json:"payer_id"`
	Amount      float64        `json:"amount"`
	Description string         `json:"description"`
	Date        string         `json:"date"`
	Splits      []ExpenseSplit `json:"splits"`
}

type ExpenseSplit struct {
	ExpenseID int     `json:"expense_id"`
	UserID    int     `json:"user_id"`
	Amount    float64 `json:"amount"`
}

func GetAllExpenses() ([]Expense, error) {
	rows, err := database.DB.Query("SELECT id, group_id, payer_id, amount, description, date FROM expenses")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	expenses := []Expense{}
	for rows.Next() {
		var e Expense
		if err := rows.Scan(&e.ID, &e.GroupID, &e.PayerID, &e.Amount, &e.Description, &e.Date); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, nil
}

func CreateExpense(e Expense) (int64, error) {
	tx, err := database.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		"INSERT INTO expenses (group_id, payer_id, amount, description, date) VALUES (?, ?, ?, ?, ?)",
		e.GroupID, e.PayerID, e.Amount, e.Description, e.Date,
	)
	if err != nil {
		return 0, err
	}

	expenseID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, split := range e.Splits {
		_, err := tx.Exec(
			"INSERT INTO expense_splits (expense_id, user_id, amount) VALUES (?, ?, ?)",
			expenseID, split.UserID, split.Amount,
		)
		if err != nil {
			return 0, err
		}
	}

	return expenseID, tx.Commit()
}

type Transaction struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
}

func GetSettlements(groupID int) ([]Transaction, error) {
	// 1. Fetch total_paid per user for the group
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

	balances := make(map[string]float64)
	for paidRows.Next() {
		var name string
		var amount float64
		paidRows.Scan(&name, &amount)
		balances[name] += amount
	}

	// 2. Fetch total_share per user for the group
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
		var amount float64
		shareRows.Scan(&name, &amount)
		balances[name] -= amount
	}

	// 3. Separate into Debtors and Creditors
	type person struct {
		name    string
		balance float64
	}
	debtors := []person{}
	creditors := []person{}

	for name, bal := range balances {
		if bal < -0.01 { // Using small epsilon for float comparison
			debtors = append(debtors, person{name, bal})
		} else if bal > 0.01 {
			creditors = append(creditors, person{name, bal})
		}
	}

	// 4. Greedy Settlement
	transactions := []Transaction{}
	i, j := 0, 0
	for i < len(debtors) && j < len(creditors) {
		debtor := &debtors[i]
		creditor := &creditors[j]

		// Amount to settle is the minimum of debtor's debt and creditor's credit
		settleAmount := -debtor.balance
		if creditor.balance < settleAmount {
			settleAmount = creditor.balance
		}

		transactions = append(transactions, Transaction{
			From:   debtor.name,
			To:     creditor.name,
			Amount: settleAmount,
		})

		debtor.balance += settleAmount
		creditor.balance -= settleAmount

		if debtor.balance >= -0.01 {
			i++
		}
		if creditor.balance <= 0.01 {
			j++
		}
	}

	return transactions, nil
}
