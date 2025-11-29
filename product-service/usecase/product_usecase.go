package usecase

import (
	"product-service/models"
	"product-service/repository"
)

func CreateProduct(name string, price float64, stock int, categoryID uint) (*models.Product, error) {
	product := &models.Product{Name: name, Price: price, Stock: stock, CategoryID: categoryID}
	err := repository.CreateProduct(product)
	return product, err
}

func GetProducts() ([]models.Product, error) {
	return repository.GetProducts()
}
