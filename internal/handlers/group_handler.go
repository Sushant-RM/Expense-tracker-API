package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"expense-tracker-api/internal/models"
	"expense-tracker-api/internal/services"
	"expense-tracker-api/internal/utils"

	"github.com/gorilla/mux"
)

func CreateGroup(w http.ResponseWriter, r *http.Request) {
	var g models.Group
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := services.CreateGroup(g)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONCreated(w, map[string]interface{}{"message": "Group created successfully", "id": id})
}

func GetGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := services.GetGroups()
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONOK(w, groups)
}

func AddMember(w http.ResponseWriter, r *http.Request) {
	groupID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	var input struct {
		UserID int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := services.AddMemberToGroup(groupID, input.UserID); err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONCreated(w, map[string]string{"message": "Member added to group"})
}

func GetSettlement(w http.ResponseWriter, r *http.Request) {
	groupID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	transactions, err := services.GetSettlements(groupID)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONOK(w, transactions)
}

func GetGroupBalances(w http.ResponseWriter, r *http.Request) {
	groupID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	balances, err := services.GetGroupBalances(groupID)
	if err != nil {
		if err.Error() == "group not found" {
			utils.JSONError(w, http.StatusNotFound, err.Error())
		} else {
			utils.JSONError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	utils.JSONOK(w, balances)
}
