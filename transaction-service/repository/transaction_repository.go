package repository

import (
	"transaction-service/database"
	"transaction-service/models"
)

func CreateTransaction(transaction *models.Transaction) error {
	return database.DB.Create(transaction).Error
}

func GetTransactions() ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := database.DB.Preload("Items").Find(&transactions).Error
	return transactions, err
}
