package main

import (
	"fmt"
	"log"
	"net/http"

	"expense-tracker-api/internal/database"
	"expense-tracker-api/internal/handlers"

	"github.com/gorilla/mux"
)

func main() {
	database.InitDB()

	r := mux.NewRouter()

	// Root health check
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Expense Tracker API is running.")
	}).Methods("GET")

	// User routes
	r.HandleFunc("/users", handlers.CreateUser).Methods("POST")
	r.HandleFunc("/users", handlers.GetUsers).Methods("GET")
	r.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT")

	// Group routes
	r.HandleFunc("/groups", handlers.CreateGroup).Methods("POST")
	r.HandleFunc("/groups", handlers.GetGroups).Methods("GET")
	r.HandleFunc("/groups/{id}/members", handlers.AddMember).Methods("POST")
	r.HandleFunc("/groups/{id}/settlement", handlers.GetSettlement).Methods("GET")
	r.HandleFunc("/groups/{id}/balances", handlers.GetGroupBalances).Methods("GET")

	// Expense routes
	r.HandleFunc("/expenses", handlers.CreateExpense).Methods("POST")
	r.HandleFunc("/expenses", handlers.GetExpenses).Methods("GET")

	log.Println("Server starting on port :8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
