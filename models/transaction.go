package Models

import "time"

type Transaction struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID   uint64    `json:"account_id"`
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	Status      float64   `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
