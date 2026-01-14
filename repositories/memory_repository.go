package repositories

import (
	"errors"
	"sync"

	"github.com/go-financial-api/models"
)

type MemoryRepository struct {
	accounts     map[string]*models.Account
	transactions map[string][]models.Transaction
	mu           sync.Mutex
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		accounts:     make(map[string]*models.Account),
		transactions: make(map[string][]models.Transaction),
	}
}

func (r *MemoryRepository) CreateAccount(account *models.Account) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accounts[account.ID] = account
}

func (r *MemoryRepository) GetAccount(id string) (*models.Account, error) {
	account, ok := r.accounts[id]
	if !ok {
		return nil, errors.New("account not found")
	}
	return account, nil
}

func (r *MemoryRepository) SaveTransaction(tx models.Transaction) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.transactions[tx.AccountID] = append(r.transactions[tx.AccountID], tx)
}

func (r *MemoryRepository) GetTransactions(accountID string) []models.Transaction {
	return r.transactions[accountID]
}
