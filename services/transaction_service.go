package services

import (
	"errors"
	"time"

	"github.com/go-financial-api/models"
	"github.com/go-financial-api/repositories"
	"github.com/google/uuid"
)

type TransactionService struct {
	repo *repositories.MemoryRepository
}

func NewTransactionService(repo *repositories.MemoryRepository) *TransactionService {
	return &TransactionService{repo: repo}
}

// GetAccountForTransaction retrieves an account for a transaction
func (s *TransactionService) GetAccountForTransaction(accountID string) (*models.Account, error) {
	if accountID == "" {
		return nil, errors.New("account ID is required")
	}

	account, err := s.repo.GetAccount(accountID)
	if err != nil {
		return nil, errors.New("account not found")
	}

	return account, nil
}

// CreateTransaction creates a new transaction (credit or debit)
func (s *TransactionService) CreateTransaction(account *models.Account, txType string, amount float64) (models.Transaction, error) {
	if txType != "credit" && txType != "debit" {
		return models.Transaction{}, errors.New("transaction type must be 'credit' or 'debit'")
	}

	if amount <= 0 {
		return models.Transaction{}, errors.New("transaction amount must be greater than zero")
	}

	if txType == "debit" && account.Balance < amount {
		return models.Transaction{}, errors.New("insufficient balance for debit")
	}

	if txType == "credit" {
		account.Balance += amount
	} else {
		account.Balance -= amount
	}

	tx := models.Transaction{
		ID:        uuid.New().String(),
		AccountID: account.ID,
		Type:      txType,
		Amount:    amount,
		CreatedAt: time.Now(),
	}

	s.repo.SaveTransaction(tx)
	return tx, nil
}

// GetTransactions retrieves all transactions for an account
func (s *TransactionService) GetTransactions(accountID string) []models.Transaction {
	return s.repo.GetTransactions(accountID)
}
