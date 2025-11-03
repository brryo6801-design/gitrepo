package Models

import "time"

type Transaction struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	AccountID   string    `json:"account_id"`
	Type        string    `json:"type"` // "deposit" or "withdrawal"
	Amount      float64   `json:"amount"`
	Status      float64   `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
