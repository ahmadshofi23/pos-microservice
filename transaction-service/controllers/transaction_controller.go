package controllers

import (
	"net/http"
	"strings"
	"transaction-service/usecase"

	"github.com/gin-gonic/gin"
)

func CreateTransaction(c *gin.Context) {
	var req struct {
		UserID uint `json:"user_id"`
		Items  []struct {
			ProductID uint `json:"product_id"`
			Quantity  int  `json:"quantity"`
		} `json:"items"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var transactionItems []usecase.TransactionItem
	for _, item := range req.Items {
		transactionItems = append(transactionItems, usecase.TransactionItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	transaction, err := usecase.CreateTransaction(req.UserID, transactionItems)
	if err != nil {
		if strings.Contains(err.Error(), "unreachable") {
			c.JSON(503, gin.H{"error": "Product service unavailable, please try later"})
			return
		}
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, transaction)
}

func GetTransactions(c *gin.Context) {
	transactions, err := usecase.GetTransactions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}
