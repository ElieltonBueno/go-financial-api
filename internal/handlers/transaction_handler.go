package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-financial-api/services"
)

type TransactionHandler struct {
	accountService     *services.AccountService
	transactionService *services.TransactionService
}

func NewTransactionHandler(
	accountService *services.AccountService,
	transactionService *services.TransactionService,
) *TransactionHandler {
	return &TransactionHandler{
		accountService:     accountService,
		transactionService: transactionService,
	}
}

func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		AccountID string  `json:"account_id"`
		Type      string  `json:"type"` // credit or debit
		Amount    float64 `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	account, err := h.accountService.GetAccount(body.AccountID)
	if err != nil {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}

	tx, err := h.transactionService.CreateTransaction(account, body.Type, body.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tx)
}

func (h *TransactionHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	accountID := r.URL.Query().Get("account_id")

	if accountID == "" {
		http.Error(w, "account_id is required", http.StatusBadRequest)
		return
	}

	transactions := h.transactionService.GetTransactions(accountID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}
