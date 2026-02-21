package handlers

import (
	"encoding/json"
	"net/http"

	"expense-tracker-api/internal/models"
	"expense-tracker-api/internal/services"
	"expense-tracker-api/internal/utils"
)

func GetExpenses(w http.ResponseWriter, r *http.Request) {
	expenses, err := services.GetAllExpenses()
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONOK(w, expenses)
}

func CreateExpense(w http.ResponseWriter, r *http.Request) {
	var e models.Expense
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := services.CreateExpense(e)
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	utils.JSONCreated(w, map[string]interface{}{"message": "Expense created successfully", "id": id})
}
