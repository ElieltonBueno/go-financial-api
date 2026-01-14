package main

import (
	"log"
	"net/http"

	"github.com/go-financial-api/internal/handlers"
	"github.com/go-financial-api/repositories"
	"github.com/go-financial-api/services"
)

func main() {
	// Initialize repository
	repo := repositories.NewMemoryRepository()

	// Initialize services
	accountService := services.NewAccountService(repo)
	transactionService := services.NewTransactionService(repo)

	// Initialize handlers
	accountHandler := handlers.NewAccountHandler(accountService)
	transactionHandler := handlers.NewTransactionHandler(accountService, transactionService)

	// Routes
	http.HandleFunc("/accounts/create", accountHandler.CreateAccount)
	http.HandleFunc("/accounts/get", accountHandler.GetAccount)
	http.HandleFunc("/accounts/deposit", accountHandler.Deposit)
	http.HandleFunc("/accounts/withdraw", accountHandler.Withdraw)

	http.HandleFunc("/transactions/create", transactionHandler.CreateTransaction)
	http.HandleFunc("/transactions/list", transactionHandler.ListTransactions)

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	log.Println("🚀 Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
