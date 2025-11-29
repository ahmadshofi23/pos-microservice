package routes

import (
	"product-service/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	r.GET("/categories", controllers.GetCategories)
	r.POST("/categories", controllers.CreateCategory)

	r.GET("/products", controllers.GetProducts)
	r.POST("/products", controllers.CreateProduct)

	r.GET("/products/:id", controllers.GetProductByID)
	r.PATCH("/products/:id/reduce-stock", controllers.ReduceStock)
}
