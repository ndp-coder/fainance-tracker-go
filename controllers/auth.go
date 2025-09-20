package controllers

import (
	"fmt"

	"net/http"

	"fainance_tracker/database"
	"fainance_tracker/middleware"
	"fainance_tracker/models"

	"github.com/gin-gonic/gin"
)



func Sigup(c *gin.Context) {
    
    var userInput struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }

   
    if err := c.ShouldBindJSON(&userInput); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid input",
            "error":   err.Error(),
        })
        return
    }

    
    user := models.User{
        Email:    userInput.Email,
        Password: userInput.Password,
    }

   
    res := database.DB.Exec("INSERT INTO users (email, password) VALUES (?, ?)", user.Email, user.Password)
	res_1 := database.DB.Exec(("INSERT INTO transactions (title, amount, category, email) VALUES (?, ?, ?, ?)"), " ", 0.0, " ", user.Email)

    if res.Error != nil {
        fmt.Println("Error inserting user:", res.Error)
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Signup failed",
        })
        return
    }

	if res_1.Error != nil {
        fmt.Println("Error inserting transaction:", res_1.Error)
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Signup failed",
        })
        return
    }
 
	token, err := middleware.GenerateToken(user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{	
			"message": "Could not generate token",
			"error":   err.Error(),
		})
		return
	}	

	res_2 := database.DB.Exec("UPDATE users SET token = ? WHERE email = ?", token, user.Email)


	if res_2.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not save token",
		})
		return
	}

	fmt.Println("User signed up:", user.Email)
	c.JSON(http.StatusOK, gin.H{ 
		"message": "Signup successful",
		"user":    user.Email,
	})
}



func VerifyPassword(inputPassword, storedPassword string) bool {
	return inputPassword == storedPassword
}	



func Login(c *gin.Context) {
	var userInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid input",
			"error":   err.Error(),
		})
		return
	}
	pass_from_db := ""
	err := database.DB.Raw("SELECT password FROM users WHERE email = ?", userInput.Email).Scan(&pass_from_db).Error
	if err != nil {	
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Login failed",
		})
		return
	}
	list_from_db := []struct {
		Title     string
		Amount    float64
		ID       int
		Category  string
		CreatedAt string
		Email     string
	}{}
	err = database.DB.Raw("SELECT * FROM transactions WHERE email = ?", userInput.Email).Scan(&list_from_db).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Login failed",
		})
		return
	} 

	var token string
	res_3 := database.DB.Raw("SELECT token FROM users WHERE email = ?", userInput.Email).Scan(&token)
	if res_3.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{	
			"message": "Could not fetch token",
			"error":   res_3.Error,
		})
		return
	}	

	fmt.Println(token)


	if VerifyPassword(userInput.Password, pass_from_db) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"user":    userInput.Email,
			"list" :  list_from_db,
			"token":   token,
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{
		"message": "Login failed",
	})
}