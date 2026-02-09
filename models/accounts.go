// package Models

// import "time"

// type Customer struct {
// 	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
// 	Name      string    `json:"name"` //استراکت  در ساخت جدول و خروجی در پایگاه داده migrate
// 	Email     string    `json:"email"`
// 	CreatedAt time.Time `json:"created_at"` // جیسون های استفاده شده اینجا برای اینه که  bindJson فرمت درست رو از کاربر دریافت کنه
// 	Phone     string    `json:"phone"`
// 	Accounts  []Account `gorm:"foreignKey:CustomerID" json:"accounts,omitempty"`
// }

// type Account struct {
// 	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
// 	CustomerID string    `json:"customer_id"`
// 	AccountNo  string    `json:"account_no" gorm:"uniqueIndex"`
// 	Type       string    `json:"type"`
// 	Status     string    `json:"status"`
// 	Balance    float64   `json:"balance"`
// 	CreatedAt  time.Time `json:"created_at"`
// }

package Models // generate id auto icrement edit

import "time"

// type Customer struct {
// 	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
// 	Name      string    `json:"name"`
// 	Email     string    `json:"email"`
// 	Phone     string    `json:"phone"`
// 	CreatedAt time.Time `json:"created_at"`
// 	Accounts  []Account `gorm:"foreignKey:CustomerID" json:"accounts,omitempty"`
// }

type Account struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerID uint64    `json:"customer_id"`
	AccountNo  string    `json:"account_no" gorm:"uniqueIndex"`
	Type       string    `json:"type"`
	Status     string    `json:"status"`
	Balance    float64   `json:"balance"`
	CreatedAt  time.Time `json:"created_at"`
}
