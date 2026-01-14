package services

import (
	"errors"
	"fmt"

	"github.com/go-financial-api/models"
	"github.com/go-financial-api/repositories"
	"github.com/google/uuid"
)

type AccountService struct {
	repo *repositories.MemoryRepository
}

func NewAccountService(repo *repositories.MemoryRepository) *AccountService {
	return &AccountService{repo: repo}
}

// CreateAccount creates a new account with initial balance validation
func (s *AccountService) CreateAccount(owner string, initialBalance float64) (*models.Account, error) {
	if owner == "" {
		return nil, errors.New("owner name is required")
	}

	if initialBalance < 0 {
		return nil, errors.New("initial balance cannot be negative")
	}

	account := &models.Account{
		ID:      uuid.New().String(),
		Owner:   owner,
		Balance: initialBalance,
	}

	s.repo.CreateAccount(account)
	return account, nil
}

// GetAccount retrieves an account by ID
func (s *AccountService) GetAccount(id string) (*models.Account, error) {
	if id == "" {
		return nil, errors.New("account ID is required")
	}

	account, err := s.repo.GetAccount(id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	return account, nil
}

// Deposit adds money to an account
func (s *AccountService) Deposit(accountID string, amount float64) (*models.Account, error) {
	if accountID == "" {
		return nil, errors.New("account ID is required")
	}

	if amount <= 0 {
		return nil, errors.New("deposit amount must be greater than zero")
	}

	account, err := s.GetAccount(accountID)
	if err != nil {
		return nil, err
	}

	account.Balance += amount
	s.repo.CreateAccount(account)

	return account, nil
}

// Withdraw removes money from an account
func (s *AccountService) Withdraw(accountID string, amount float64) (*models.Account, error) {
	if accountID == "" {
		return nil, errors.New("account ID is required")
	}

	if amount <= 0 {
		return nil, errors.New("withdrawal amount must be greater than zero")
	}

	account, err := s.GetAccount(accountID)
	if err != nil {
		return nil, err
	}

	if account.Balance < amount {
		return nil, errors.New("insufficient balance for withdrawal")
	}

	account.Balance -= amount
	s.repo.CreateAccount(account)

	return account, nil
}

// GetBalance returns the current balance of an account
func (s *AccountService) GetBalance(accountID string) (float64, error) {
	account, err := s.GetAccount(accountID)
	if err != nil {
		return 0, err
	}

	return account.Balance, nil
}
