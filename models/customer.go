package Models

import (
	"time"
)

type Customer struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	Accounts  []Account `gorm:"foreignKey:CustomerID" json:"accounts,omitempty"`
}
