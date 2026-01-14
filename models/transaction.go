package models

import "time"

type Transaction struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Type      string    `json:"type"` // credit or debit
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}
