package controllers

import (
	"encoding/json"
	"net/http"
	"product-service/database"
	"product-service/models"
	"product-service/repository"
	"product-service/usecase"
	"strconv"
	"time"

	redisdb "product-service/redis"

	"github.com/gin-gonic/gin"
)

func CreateCategory(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category, err := usecase.CreateCategory(req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, category)
}

func GetCategories(c *gin.Context) {
	categories, err := usecase.GetCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}

func CreateProduct(c *gin.Context) {
	var req struct {
		Name       string  `json:"name"`
		Price      float64 `json:"price"`
		Stock      int     `json:"stock"`
		CategoryID uint    `json:"category_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := usecase.CreateProduct(req.Name, req.Price, req.Stock, req.CategoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, product)
}

func GetProducts(c *gin.Context) {
	// 🔥 cek cache dulu
	val, _ := redisdb.Client.Get(redisdb.Ctx, "products").Result()
	if val != "" {
		var products []models.Product
		json.Unmarshal([]byte(val), &products)
		c.JSON(200, gin.H{"cache": true, "data": products})
		return
	}

	// kalau tidak ada cache → ambil dari DB
	var products []models.Product
	database.DB.Find(&products)

	// simpan ke redis cache ⏳ (expired 60 detik)
	bytes, _ := json.Marshal(products)
	redisdb.Client.Set(redisdb.Ctx, "products", bytes, 60*time.Second)

	c.JSON(200, gin.H{"cache": false, "data": products})
}

func GetProductByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := repository.GetProductByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "product not found"})
		return
	}
	c.JSON(200, product)
}

func ReduceStock(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req struct {
		Quantity int `json:"quantity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	product, err := repository.GetProductByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "product not found"})
		return
	}

	if product.Stock < req.Quantity {
		c.JSON(400, gin.H{"error": "not enough stock"})
		return
	}

	product.Stock -= req.Quantity
	repository.UpdateProduct(product)
	c.JSON(200, product)
}
