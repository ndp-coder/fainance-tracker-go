package routes

import (
	"fainance_tracker/controllers"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(r*gin.Engine){
	r.POST("/sigup",controllers.Sigup)
	r.POST("/login",controllers.Login)

}



func TransactionRoutes(r*gin.Engine){
	r.GET("/transactions",controllers.GetTransactions)
	r.POST("/transactions",controllers.PostTransactions)
	r.DELETE("/transactions",controllers.DeleteTransaction)
}