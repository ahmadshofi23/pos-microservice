package repository

import (
	"product-service/database"
	"product-service/models"
)

func CreateProduct(product *models.Product) error {
	return database.DB.Create(product).Error
}

func GetProducts() ([]models.Product, error) {
	var products []models.Product
	err := database.DB.Find(&products).Error
	return products, err
}

func GetProductByID(id uint) (*models.Product, error) {
	var product models.Product
	err := database.DB.First(&product, id).Error
	return &product, err
}

func UpdateProduct(product *models.Product) error {
	return database.DB.Save(product).Error
}
