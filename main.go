package main

import (
	"Gorm/auth"
	Models "Gorm/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB
var err error
var jwtSecret = []byte("your-simple-secret-key")

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type Claims struct {
	CustomerID string `json:"customer_id"`
	Email      string `json:"email"`
	jwt.StandardClaims
}

func main() {
	dsn := "host=localhost user=postgres password=123 dbname=postgres port=5432 sslmode=disable" // اتصال دیتابیس به gorm
	// dsn := fmt.Sprintf(
	// 	"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
	// 	os.Getenv("DB_HOST"),
	// 	os.Getenv("DB_USER"),
	// 	os.Getenv("DB_PASSWORD"),
	// 	os.Getenv("DB_NAME"),
	// 	os.Getenv("DB_PORT"),
	// )
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database", err)
	}

	if err := db.AutoMigrate(&Models.Customer{}, &Models.Account{}, &Models.Transaction{}); err != nil {
		log.Fatal("failed to migrate database: ", err)
	}

	// db.Migrator().DropTable(&Models.Account{}, &Models.Customer{}) // AI wrote this

	// // Migrate in correct order (Customer first, then Account)
	// if err := db.AutoMigrate(&Models.Customer{}); err != nil {
	// 	log.Fatal("Failed to migrate Customer:", err)
	// }
	// if err := db.AutoMigrate(&Models.Account{}); err != nil {
	// 	log.Fatal("Failed to migrate Account:", err) //here
	// }

	router := gin.Default() //راه‌اندازی وب سرور
	//نمایش دادن روت‌ها به وب
	router.POST("/login", Login) // Add login route
	router.POST("/customers", CreateCustomer)

	// Protected routes
	authGroup := router.Group("/")
	authGroup.Use(auth.AuthMiddleware()) // Apply auth middleware to all routes below

	authGroup.GET("/customers", GetAllCustomers)
	authGroup.GET("/customers/:customer_id", GetCustomer)
	authGroup.PUT("/customers/:customer_id", UpdateCustomer)

	authGroup.POST("/customers/:customer_id/accounts", CreateAccount)
	authGroup.GET("/customers/:customer_id/accounts", GetCustomerAccounts)
	authGroup.GET("/accounts/:account_no", GetAccount)
	authGroup.PUT("/accounts/:account_id/balance", UpdateAccountBalance)
	authGroup.POST("/customers/:customer_id/accounts/:account_id/deposit", Deposit)
	authGroup.POST("/customers/:customer_id/accounts/:account_id/withdraw", Withdraw)
	authGroup.GET("/customers/:customer_id/accounts/:account_id/transactions", GetAccountTransactions)

	router.Run(":8080")

}

func Login(c *gin.Context) {
	var loginData struct {
		ID string `json:"id" binding:"required"`
	}

	if err := c.BindJSON(&loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if customer exists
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
	var Customer Models.Customer
	if err := c.BindJSON(&Customer); err != nil {
		return
	}
	Customer.ID = generateID()
	Customer.CreatedAt = time.Now()

	if err := db.Create(&Customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, Customer)
}

func GetAllCustomers(c *gin.Context) {
	var Customer []Models.Customer
	if err := db.Find(&Customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}) // here- Error func
		return

	}
	c.JSON(http.StatusOK, Customer)

}

func GetCustomer(c *gin.Context) {
	id := c.Param("customer_id") //pulls the id data from the URL path and assigns it to the id variable.

	var Customer Models.Customer
	if err := db.Preload("Accounts").First(&Customer, "id = ? ", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Customer not found"})
		return
	}
	c.JSON(http.StatusOK, Customer)

}

func UpdateCustomer(c *gin.Context) {
	id := c.Param("customer_id")
	var Customer Models.Customer
	if err := db.Find(&Customer, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
		return

	}
	if err := c.BindJSON(&Customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, Customer)
}
func CreateAccount(c *gin.Context) {
	customerID := c.Param("customer_id")

	// Verify the authenticated customer matches the URL parameter
	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	var account Models.Account
	if err := c.BindJSON(&account); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set the customer ID from URL parameter
	account.CustomerID = customerID

	var Customer Models.Customer
	if err := db.First(&Customer, "id= ?", account.CustomerID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "customer doesn not exist"})
		return
	}

	account.ID = generateID()
	account.AccountNo = generateAccountNo()
	account.CreatedAt = time.Now()
	account.Status = "active"

	if err := db.Create(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

func GetCustomerAccounts(c *gin.Context) {
	CustomerID := c.Param("customer_id") //ورودی از URL میگیره
	var accounts []Models.Account
	if err := db.Where("customer_id = ?", CustomerID).Find(&accounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}
	c.JSON(http.StatusOK, accounts)

}

func GetAccount(c *gin.Context) {
	accountNo := c.Param("id")
	var account Models.Account
	if err := db.First(&account, "id= ?", accountNo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account was not found"})
		return

	}
	c.JSON(http.StatusOK, account)

}

func UpdateAccountBalance(c *gin.Context) {
	accountID := c.Param("customer_id")
	var account Models.Account

	if err := db.First(&account, "id = ? ", accountID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "image not found"})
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

		c.JSON(http.StatusInternalServerError, gin.H{"error:": err.Error()})

		return

	}

	c.JSON(http.StatusOK, account)

}

func generateID() string {

	return time.Now().Format("20060102150405")
}

func generateAccountNo() string {
	return "ACC" + time.Now().Format("20060102150405")

}
func checkAccountOwnership(c *gin.Context, accountID string) bool {
	customerID, exists := c.Get("customer_id")
	if !exists {
		return false
	}

	var account Models.Account
	if err := db.First(&account, "id = ? AND customer_id = ?", accountID, customerID).Error; err != nil {
		return false
	}
	return true
}

// func getAccountWithOwnershipCheck(customerID string, accountID string) (*Models.Account, error) {
// 	var account Models.Account
// 	if err := db.First(&account, "id = ? AND customer_id = ?", accountID, customerID).Error; err != nil {
// 		return nil, err
// 	}
// 	return &account, nil
// }

func Deposit(c *gin.Context) {
	customerID := c.Param("customer_id")
	accountID := c.Param("account_id")

	// Get customer ID from token instead of URL parameter
	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID {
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

	tx := db.Begin()

	account.Balance += request.Amount
	if err := tx.Save(&account).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update balance"})
		return
	}

	transaction := Models.Transaction{
		ID:          generateID(),
		AccountID:   accountID,
		Type:        "deposit",
		Amount:      request.Amount,
		Status:      request.Amount, // Positive for deposit
		Description: request.Description,
		CreatedAt:   time.Now(),
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction record"})
		return
	}

	tx.Commit() // تغییرات بالانس رو ثبت میکنه ، لاگ و تغییر عدد بالانس

	c.JSON(http.StatusOK, gin.H{
		"message":     "Deposit successful",
		"new_balance": account.Balance,
		"transaction": transaction,
	})
}

func Withdraw(c *gin.Context) {
	customerID := c.Param("customer_id")
	accountID := c.Param("account_id")

	// Get customer ID from token instead of URL parameter
	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID {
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
		ID:          generateID(),
		AccountID:   accountID,
		Type:        "withdrawal",
		Amount:      request.Amount,
		Status:      -request.Amount, // Negative for withdrawal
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
	customerID := c.Param("customer_id")
	accountID := c.Param("account_id")

	// Get customer ID from token instead of URL parameter
	authenticatedCustomerID, _ := c.Get("customer_id")
	if customerID != authenticatedCustomerID {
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
