package main

import (
	"fainance_tracker/database"
	"fainance_tracker/routes"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}


	database.ConnectDB()
	fmt.Println("Database connected successfully")

	router := gin.Default()

	router.GET("/dbCheck", func(c *gin.Context) {
		if err := database.DB.Exec("SELECT 1").Error; err != nil {
			c.JSON(500, gin.H{
				"status":  "error",
				"message": "Database connection failed",
			})
			return
		}
		c.JSON(200, gin.H{
			"status": "connected123",
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Personal Finance Tracker API is running",
		})
	})

	routes.AuthRoutes(router)
	routes.TransactionRoutes(router)

	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}


	log.Printf("Server running on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
