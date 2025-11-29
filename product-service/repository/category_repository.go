package repository

import (
	"product-service/database"
	"product-service/models"
)

func CreateCategory(category *models.Category) error {
	return database.DB.Create(category).Error
}

func GetCategories() ([]models.Category, error) {
	var categories []models.Category
	err := database.DB.Find(&categories).Error
	return categories, err
}
