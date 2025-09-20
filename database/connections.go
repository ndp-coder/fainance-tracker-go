package database

import (
	"fmt"
	"log"
	"os"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB 

func ConnectDB(){
	dsn := os.Getenv("DB_DSN")
	db , err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("",err)
	}
	DB = db 
	fmt.Println("connected successfully")
}