// package main

// import (
// 	"Gorm/auth"
// 	Models "Gorm/models"
// 	"fmt"
// 	"log"
// 	"net/http"
// 	"strconv"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/driver/postgres"
// 	"gorm.io/gorm"
// )

// var db *gorm.DB
// var err error

// func main() {
// 	dsn := "host=localhost user=postgres password=123 dbname=postgres port=5432 sslmode=disable"
// 	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
// 	if err != nil {
// 		log.Fatal("failed to connect to database", err)
// 	}

// 	if err := db.AutoMigrate(&Models.Customer{}, &Models.Account{}, &Models.Transaction{}); err != nil {
// 		log.Fatal("failed to migrate database: ", err)
// 	}

// 	router := gin.Default()

// 	router.POST("/login", Login)
// 	router.POST("/customers", CreateCustomer)

// 	// Protected routes
// 	authGroup := router.Group("/")
// 	authGroup.Use(auth.AuthMiddleware())

// 	authGroup.GET("/customers", GetAllCustomers)
// 	authGroup.GET("/customers/:customer_id", GetCustomer)
// 	authGroup.PUT("/customers/:customer_id", UpdateCustomer)

// 	authGroup.POST("/customers/:customer_id/accounts", CreateAccount)
// 	authGroup.GET("/customers/:customer_id/accounts", GetCustomerAccounts)
// 	authGroup.GET("/accounts/:account_id", GetAccount)
// 	authGroup.PUT("/accounts/:account_id/balance", UpdateAccountBalance)
// 	authGroup.POST("/customers/:customer_id/accounts/:account_id/deposit", Deposit)
// 	authGroup.POST("/customers/:customer_id/accounts/:account_id/withdraw", Withdraw)
// 	authGroup.GET("/customers/:customer_id/accounts/:account_id/transactions", GetAccountTransactions)

// 	router.Run(":8080")
// }

// func Login(c *gin.Context) {
// 	var loginData struct {
// 		ID uint `json:"id" binding:"required"` // Change to uint
// 	}

// 	if err := c.BindJSON(&loginData); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// Check if customer exists
// 	var customer Models.Customer
// 	if err := db.First(&customer, "id = ?", loginData.ID).Error; err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	token, err := auth.GenerateToken(customer.ID) // Now passing uint directly
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"token":    token,
// 		"customer": customer,
// 	})
// }

// func CreateCustomer(c *gin.Context) {
// 	var customer Models.Customer
// 	if err := c.BindJSON(&customer); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	customer.CreatedAt = time.Now()

// 	if err := db.Create(&customer).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusCreated, customer)
// }

// func GetAllCustomers(c *gin.Context) {
// 	var customers []Models.Customer
// 	if err := db.Find(&customers).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusOK, customers)
// }

// func GetCustomer(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	var customer Models.Customer
// 	if err := db.Preload("Accounts").First(&customer, "id = ?", uint(customerID)).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"message": "Customer not found"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, customer)
// }

// func UpdateCustomer(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	var customer Models.Customer
// 	if err := db.First(&customer, "id = ?", uint(customerID)).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
// 		return
// 	}

// 	if err := c.BindJSON(&customer); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if err := db.Save(&customer).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, customer)
// }

// func CreateAccount(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	// Verify the authenticated customer matches the URL parameter
// 	authenticatedCustomerID, _ := c.Get("customer_id")
// 	if uint(customerID) != authenticatedCustomerID {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
// 		return
// 	}

// 	var account Models.Account
// 	if err := c.BindJSON(&account); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// Set the customer ID from URL parameter
// 	account.CreatedAt = time.Now()
// 	account.Status = "active"

// 	// Generate account number
// 	account.AccountNo = "ACC" + fmt.Sprintf("%d", time.Now().Unix())

// 	if err := db.Create(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, account)
// }

// func GetCustomerAccounts(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	var accounts []Models.Account
// 	if err := db.Where("customer_id = ?", uint(customerID)).Find(&accounts).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusOK, accounts)
// }

// func GetAccount(c *gin.Context) {
// 	accountID, err := strconv.ParseUint(c.Param("account_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
// 		return
// 	}

// 	var account Models.Account
// 	if err := db.First(&account, "id = ?", uint(accountID)).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, account)
// }

// func UpdateAccountBalance(c *gin.Context) {
// 	accountID, err := strconv.ParseUint(c.Param("account_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
// 		return
// 	}

// 	var account Models.Account
// 	if err := db.First(&account, "id = ?", uint(accountID)).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"message": "Account not found"})
// 		return
// 	}

// 	var updateData struct {
// 		Balance float64 `json:"balance"`
// 	}

// 	if err := c.BindJSON(&updateData); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	account.Balance = updateData.Balance

// 	if err := db.Save(&account).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, account)
// }

// func checkAccountOwnership(c *gin.Context, accountID uint) bool {
// 	customerID, exists := c.Get("customer_id")
// 	if !exists {
// 		return false
// 	}

// 	var account Models.Account
// 	if err := db.First(&account, "id = ? AND customer_id = ?", accountID, customerID).Error; err != nil {
// 		return false
// 	}
// 	return true
// }

// func Deposit(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	accountID, err := strconv.ParseUint(c.Param("account_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
// 		return
// 	}

// 	// Verify authentication
// 	authenticatedCustomerID, _ := c.Get("customer_id")
// 	if uint(customerID) != authenticatedCustomerID {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
// 		return
// 	}

// 	if !checkAccountOwnership(c, uint(accountID)) {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Account does not belong to this customer"})
// 		return
// 	}

// 	var account Models.Account
// 	if err := db.First(&account, "id = ?", uint(accountID)).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
// 		return
// 	}

// 	var request struct {
// 		Amount      float64 `json:"amount" binding:"required"`
// 		Description string  `json:"description"`
// 	}

// 	if err := c.BindJSON(&request); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if request.Amount <= 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
// 		return
// 	}

// 	tx := db.Begin()

// 	account.Balance += request.Amount
// 	if err := tx.Save(&account).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
// 		return
// 	}

// 	transaction := Models.Transaction{
// 		AccountID:   uint(accountID),
// 		Type:        "deposit",
// 		Amount:      request.Amount,
// 		Description: request.Description,
// 		CreatedAt:   time.Now(),
// 	}

// 	if err := tx.Create(&transaction).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction record"})
// 		return
// 	}

// 	tx.Commit()

// 	c.JSON(http.StatusOK, gin.H{
// 		"message":     "Deposit successful",
// 		"new_balance": account.Balance,
// 		"transaction": transaction,
// 	})
// }

// func Withdraw(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	accountID, err := strconv.ParseUint(c.Param("account_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
// 		return
// 	}

// 	// Verify authentication
// 	authenticatedCustomerID, _ := c.Get("customer_id")
// 	if uint(customerID) != authenticatedCustomerID {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
// 		return
// 	}

// 	if !checkAccountOwnership(c, uint(accountID)) {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Account does not belong to this customer"})
// 		return
// 	}

// 	var account Models.Account
// 	if err := db.First(&account, "id = ?", uint(accountID)).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
// 		return
// 	}

// 	var request struct {
// 		Amount      float64 `json:"amount" binding:"required"`
// 		Description string  `json:"description"`
// 	}

// 	if err := c.BindJSON(&request); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if request.Amount <= 0 {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
// 		return
// 	}

// 	if account.Balance < request.Amount {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient balance"})
// 		return
// 	}

// 	tx := db.Begin()

// 	account.Balance -= request.Amount
// 	if err := tx.Save(&account).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
// 		return
// 	}

// 	transaction := Models.Transaction{
// 		AccountID:   uint(accountID),
// 		Type:        "withdrawal",
// 		Amount:      request.Amount,
// 		Description: request.Description,
// 		CreatedAt:   time.Now(),
// 	}

// 	if err := tx.Create(&transaction).Error; err != nil {
// 		tx.Rollback()
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction record"})
// 		return
// 	}

// 	tx.Commit()

// 	c.JSON(http.StatusOK, gin.H{
// 		"message":     "Withdrawal successful",
// 		"new_balance": account.Balance,
// 		"transaction": transaction,
// 	})
// }

// func GetAccountTransactions(c *gin.Context) {
// 	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
// 		return
// 	}

// 	accountID, err := strconv.ParseUint(c.Param("account_id"), 10, 32)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
// 		return
// 	}

// 	// Verify authentication
// 	authenticatedCustomerID, _ := c.Get("customer_id")
// 	if uint(customerID) != authenticatedCustomerID {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
// 		return
// 	}

// 	if !checkAccountOwnership(c, uint(accountID)) {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Account does not belong to this customer"})
// 		return
// 	}

// 	var transactions []Models.Transaction
// 	if err := db.Where("account_id = ?", uint(accountID)).Order("created_at DESC").Find(&transactions).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, transactions)
// }

package main

import (
	"bank-user/auth"
	Models "bank-user/models"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB
var err error

func main() {

	// dsn := "host=localhost user=postgres password=123 dbname=postgres port=5432 sslmode=disable"

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "123"),
		getEnv("DB_NAME", "postgres"),
		getEnv("DB_PORT", "5432"),
	)

	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("failed to connect to database", err)
	}

	// Drop all tables to reset (remove this in production)
	// db.Migrator().DropTable(&Models.Transaction{})
	// db.Migrator().DropTable(&Models.Account{})
	// db.Migrator().DropTable(&Models.Customer{})

	// Migrate tables
	if err := db.AutoMigrate(&Models.Customer{}, &Models.Account{}, &Models.Transaction{}); err != nil {
		log.Fatal("failed to migrate database: ", err)
	}

	router := gin.Default()

	// Public routes
	router.POST("/login", Login)
	router.POST("/customers", CreateCustomer)

	// Protected routes
	authGroup := router.Group("/")
	authGroup.Use(auth.AuthMiddleware())

	authGroup.GET("/customers", GetAllCustomers)
	authGroup.GET("/customers/:customer_id", GetCustomer)
	authGroup.PUT("/customers/:customer_id", UpdateCustomer)

	authGroup.POST("/customers/:customer_id/accounts", CreateAccount)
	authGroup.GET("/customers/:customer_id/accounts", GetCustomerAccounts)
	authGroup.GET("/accounts/:account_id", GetAccount)
	authGroup.PUT("/accounts/:account_id/balance", UpdateAccountBalance)
	authGroup.POST("/customers/:customer_id/accounts/:account_id/deposit", Deposit)
	authGroup.POST("/customers/:customer_id/accounts/:account_id/withdraw", Withdraw)
	authGroup.GET("/customers/:customer_id/accounts/:account_id/transactions", GetAccountTransactions)

	router.Run(":8080")
}
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
func Login(c *gin.Context) {
	var loginData struct {
		ID string `json:"id" binding:"required"`
	}

	if err := c.BindJSON(&loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var customer Models.Customer
	if err := db.First(&customer, "id = ?", loginData.ID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid customer ID"})
		return
	}

	token, err := auth.GenerateToken(customer.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"customer": customer,
	})
}

func CreateCustomer(c *gin.Context) {
	var customer Models.Customer
	if err := c.BindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customer.CreatedAt = time.Now()

	if err := db.Create(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, customer)
}

func GetAllCustomers(c *gin.Context) {
	var customers []Models.Customer
	if err := db.Find(&customers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, customers)
}

func GetCustomer(c *gin.Context) {
	id := c.Param("customer_id")

	var customer Models.Customer
	if err := db.Preload("Accounts").First(&customer, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Customer not found"})
		return
	}
	c.JSON(http.StatusOK, customer)
}

func UpdateCustomer(c *gin.Context) {
	id := c.Param("customer_id")
	var customer Models.Customer
	if err := db.First(&customer, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
		return
	}
	if err := c.BindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Save(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, customer)
}

func CreateAccount(c *gin.Context) {
	customerIDStr := c.Param("customer_id")
	customerID, err := strconv.ParseUint(customerIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID.(uint64) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	var account Models.Account
	if err := c.BindJSON(&account); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account.CustomerID = customerID
	account.CreatedAt = time.Now()
	account.Status = "active"
	account.AccountNo = generateAccountNo()

	if err := db.Create(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

func GetCustomerAccounts(c *gin.Context) {
	customerID := c.Param("customer_id")
	var accounts []Models.Account
	if err := db.Where("customer_id = ?", customerID).Find(&accounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, accounts)
}

func GetAccount(c *gin.Context) {
	accountID := c.Param("account_id")
	var account Models.Account
	if err := db.First(&account, "id = ?", accountID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account was not found"})
		return
	}
	c.JSON(http.StatusOK, account)
}

func UpdateAccountBalance(c *gin.Context) {
	accountID := c.Param("account_id")
	var account Models.Account

	if err := db.First(&account, "id = ?", accountID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "account not found"})
		return
	}

	var updateData struct {
		Balance float64 `json:"balance"`
	}

	if err := c.BindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account.Balance = updateData.Balance

	if err := db.Save(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, account)
}

func generateAccountNo() string {
	return "ACC" + time.Now().Format("20060102150405")
}

func checkAccountOwnership(c *gin.Context, accountIDStr string) bool {
	// --- FIXED: convert accountID to uint64 ---
	accountID, err := strconv.ParseUint(accountIDStr, 10, 64)
	if err != nil {
		return false
	}

	customerID, exists := c.Get("customer_id")
	if !exists {
		return false
	}

	var account Models.Account
	if err := db.First(&account, "id = ? AND customer_id = ?", accountID, customerID.(uint64)).Error; err != nil {
		return false
	}
	return true
}

func Deposit(c *gin.Context) {
	// --- FIXED: convert URL param from string to uint64 ---
	customerIDStr := c.Param("customer_id")
	customerID, err := strconv.ParseUint(customerIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	accountID := c.Param("account_id") // accountID can remain string

	// --- FIXED: cast JWT customer_id to uint64 and compare ---
	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID.(uint64) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// --- FIXED: check ownership ---
	if !checkAccountOwnership(c, accountID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account does not belong to this customer"})
		return
	}

	var account Models.Account
	if err := db.First(&account, "id = ?", accountID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}

	var request struct {
		Amount      float64 `json:"amount" binding:"required"`
		Description string  `json:"description"`
	}

	if err := c.BindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if request.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
		return
	}

	tx := db.Begin()

	account.Balance += request.Amount
	if err := tx.Save(&account).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		return
	}

	transaction := Models.Transaction{
		AccountID:   account.ID,
		Type:        "deposit",
		Amount:      request.Amount,
		Status:      request.Amount,
		Description: request.Description,
		CreatedAt:   time.Now(),
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction record"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message":     "Deposit successful",
		"new_balance": account.Balance,
		"transaction": transaction,
	})
}

func Withdraw(c *gin.Context) {
	accountID := c.Param("account_id")

	customerIDStr := c.Param("customer_id")
	customerID, err := strconv.ParseUint(customerIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID.(uint64) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	if !checkAccountOwnership(c, accountID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account does not belong to this customer"})
		return
	}

	var account Models.Account
	if err := db.First(&account, "id = ?", accountID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}

	var request struct {
		Amount      float64 `json:"amount" binding:"required"`
		Description string  `json:"description"`
	}

	if err := c.BindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if request.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
		return
	}

	if account.Balance < request.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient balance"})
		return
	}

	tx := db.Begin()

	account.Balance -= request.Amount
	if err := tx.Save(&account).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		return
	}

	transaction := Models.Transaction{
		AccountID:   account.ID,
		Type:        "withdrawal",
		Amount:      request.Amount,
		Status:      -request.Amount,
		Description: request.Description,
		CreatedAt:   time.Now(),
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction record"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message":     "Withdrawal successful",
		"new_balance": account.Balance,
		"transaction": transaction,
	})
}

func GetAccountTransactions(c *gin.Context) {
	// --- FIXED: convert URL param ---
	customerIDStr := c.Param("customer_id")
	customerID, err := strconv.ParseUint(customerIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	accountID := c.Param("account_id")

	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID.(uint64) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	if !checkAccountOwnership(c, accountID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account does not belong to this customer"})
		return
	}

	var transactions []Models.Transaction
	if err := db.Where("account_id = ?", accountID).Order("created_at DESC").Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}
