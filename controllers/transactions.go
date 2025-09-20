package controllers

import (
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "fainance_tracker/database"
    "fainance_tracker/models"
)

var jwtKey = []byte("my_super_secret_key")

type Claims struct {
    Email string `json:"email"`
    jwt.RegisteredClaims
}

// GET /transactions
func GetTransactions(c *gin.Context) {
    tokenString := c.GetHeader("Authorization")
    if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
        tokenString = tokenString[7:]
    }

    claims := &Claims{}
    token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
        return jwtKey, nil
    })

    if err != nil || !token.Valid {
        fmt.Println("Token parse error:", err)
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired token"})
        return
    }

    fmt.Println("Email from token:", claims.Email)

    // Fetch transactions from DB
    var transactions []models.Transaction
    result := database.DB.Where("email = ?", claims.Email).Order("created_at desc").Find(&transactions)

    if result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to fetch transactions",
            "error":   result.Error.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Transactions fetched successfully",
        "data":    transactions,
    })
}

// POST /transactions
func PostTransactions(c *gin.Context) {
    tokenString := c.GetHeader("Authorization")
    if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
        tokenString = tokenString[7:]
    }

    claims := &Claims{}
    token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
        return jwtKey, nil
    })

    if err != nil || !token.Valid {
        fmt.Println("Token parse error:", err)
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired token"})
        return
    }

    fmt.Println("Email from token:", claims.Email)

    var userInput struct {
        Title    string  `json:"title"`
        Amount   float64 `json:"amount"`
        Category string  `json:"category"`
    }

    if err := c.ShouldBindJSON(&userInput); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid input",
            "error":   err.Error(),
        })
        return
    }

    // Create new transaction
    transaction := models.Transaction{
        Title:     userInput.Title,
        Amount:    userInput.Amount,
        Category:  userInput.Category,
        Email:     claims.Email,
        CreatedAt: time.Now(),
    }

    if err := database.DB.Create(&transaction).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create transaction", "error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message":     "Transaction created successfully",
        "transaction": transaction,
    })
}


func DeleteTransaction(c *gin.Context) {

	tokenString := c.GetHeader("Authorization") 
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}	
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})	

	if err != nil || !token.Valid {
		fmt.Println("Token parse error:", err)
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid or expired token"})
		return
	}
	fmt.Println("Email from token:", claims.Email)

	var userInput struct {
        Title    string  `json:"title"`
        Amount   float64 `json:"amount"`
        Category string  `json:"category"`
    }

    if err := c.ShouldBindJSON(&userInput); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid input",
            "error":   err.Error(),
        })
        return
    }

	result := database.DB.Where("email = ? AND title = ? AND amount = ? AND category = ?", claims.Email, userInput.Title, userInput.Amount, userInput.Category).Delete(&models.Transaction{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete transaction",
			"error":   result.Error.Error(),
		})
		return
	}	
	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction deleted successfully",
	})
	
}