package models

// User represents a registered participant.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

// Group is a shared container for expenses.
type Group struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ExpenseSplit records one user's share of an expense.
type ExpenseSplit struct {
	ExpenseID int     `json:"expense_id"`
	UserID    int     `json:"user_id"`
	Amount    float64 `json:"amount"` // dollars (converted to cents in service layer)
}

// Expense is a payment made by one user on behalf of the group.
type Expense struct {
	ID          int            `json:"id"`
	GroupID     int            `json:"group_id"`
	PayerID     int            `json:"payer_id"`
	Amount      float64        `json:"amount"` // dollars (converted to cents in service layer)
	Description string         `json:"description"`
	Date        string         `json:"date"`
	Splits      []ExpenseSplit `json:"splits"`
}

// Transaction is an output-only type representing a single settlement payment.
type Transaction struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"` // dollars
}

// UserBalance is an output-only type representing a user's net balance in a group.
// Positive = owed money by others; Negative = owes money to others.
type UserBalance struct {
	UserName string  `json:"user_name"`
	Balance  float64 `json:"balance"` // dollars (positive = creditor, negative = debtor)
}
