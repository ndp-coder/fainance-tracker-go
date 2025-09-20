package models

import (

	"time"
)

type Transaction struct {
	ID        int64     `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	Amount    float64   `json:"amount" db:"amount"`
	Category  string    `json:"category" db:"category"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	Email     string    `json:"email" db:"email"`
} 

type User struct {
	Email       string       `json:"email" db:"email"`
	Password    string       `json:"password" db:"password"`
	Token       string       `json:"token" db:"token"`
	Transactions []Transaction `json:"transactions" db:"-"`
}