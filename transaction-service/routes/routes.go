package routes

import (
	"transaction-service/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/transactions", controllers.CreateTransaction)
	r.GET("/transactions", controllers.GetTransactions)

	return r
}
