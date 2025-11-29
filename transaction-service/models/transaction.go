package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	UserID    uint              `json:"user_id"`
	Items     []TransactionItem `gorm:"foreignKey:TransactionID"`
	Total     float64           `json:"total"`
	CreatedAt time.Time         `json:"created_at"`
}
