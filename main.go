package main

import (
	"encoding/json"
	"expense-tracker-api/internal/database"
	"expense-tracker-api/internal/handlers"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize Database
	database.InitDB()

	// Initialize Router
	r := mux.NewRouter()

	// Routes
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Welcome to Expense Tracker API!",
			"version": "1.0",
			"health":  "/health",
		})
	}).Methods("GET")

	r.HandleFunc("/health", handlers.HealthCheck).Methods("GET")

	// User Routes
	r.HandleFunc("/users", handlers.GetUsers).Methods("GET")
	r.HandleFunc("/users", handlers.CreateUser).Methods("POST")
	r.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT")

	// Group Routes
	r.HandleFunc("/groups", handlers.GetGroups).Methods("GET")
	r.HandleFunc("/groups", handlers.CreateGroup).Methods("POST")
	r.HandleFunc("/groups/{id}/members", handlers.AddMember).Methods("POST")
	r.HandleFunc("/groups/{id}/settlement", handlers.GetSettlement).Methods("GET")

	// Expense Routes
	r.HandleFunc("/expenses", handlers.GetExpenses).Methods("GET")
	r.HandleFunc("/expenses", handlers.CreateExpense).Methods("POST")

	// Start Server
	port := ":8080"
	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(port, r))
}
