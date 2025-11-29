package usecase

import (
	"product-service/models"
	"product-service/repository"
)

func CreateCategory(name string) (*models.Category, error) {
	category := &models.Category{Name: name}
	err := repository.CreateCategory(category)
	return category, err
}

func GetCategories() ([]models.Category, error) {
	return repository.GetCategories()
}
