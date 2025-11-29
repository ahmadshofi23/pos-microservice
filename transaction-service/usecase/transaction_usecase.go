package usecase

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
	"transaction-service/models"
	"transaction-service/repository"

	"github.com/sony/gobreaker"
)

// TransactionItem input dari controller
type TransactionItem struct {
	ProductID uint
	Quantity  int
	Total     float64
}

// ProductServiceURL alamat service product
var (
	ProductServiceURL = "http://localhost:8001" // product-service berjalan di port 8081
	cbProduct         *gobreaker.CircuitBreaker
)

type Product struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

func init() {
	settings := gobreaker.Settings{
		Name:        "ProductServiceCB",
		MaxRequests: 3,                // saat half-open, ijinkan sejumlah request uji
		Interval:    60 * time.Second, // reset counts every x
		Timeout:     10 * time.Second, // waktu open -> half-open
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// buka jika lebih dari 5 kegagalan beruntun
			return counts.ConsecutiveFailures > 5
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			// optional: log perubahan state (bisa diganti dengan logger)
			fmt.Printf("[CB] %s state change: %v -> %v\n", name, from, to)
		},
	}
	cbProduct = gobreaker.NewCircuitBreaker(settings)
}

// helper: do HTTP request with circuit breaker
func httpDoWithCB(req *http.Request) (*http.Response, error) {
	res, err := cbProduct.Execute(func() (interface{}, error) {
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		// consider 5xx as errors to trip CB
		if resp.StatusCode >= 500 {
			// read body for debug then close
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			resp.Body.Close()
			return nil, fmt.Errorf("product service server error: %s", string(body))
		}
		return resp, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(*http.Response), nil
}

// GetProduct mengambil product dari product-service via HTTP
func GetProduct(productID uint) (*Product, error) {
	url := fmt.Sprintf("%s/products/%d", ProductServiceURL, productID)
	req, _ := http.NewRequest("GET", url, nil)

	resp, err := httpDoWithCB(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("product not found")
	}

	var product Product
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, err
	}
	return &product, nil
}

// ReduceStock mengurangi stock di product-service via HTTP
func ReduceStock(productID uint, quantity int) error {
	bodyMap := map[string]int{"quantity": quantity}
	bodyBytes, _ := json.Marshal(bodyMap)
	req, _ := http.NewRequest("PATCH", fmt.Sprintf("%s/products/%d/reduce-stock", ProductServiceURL, productID), bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpDoWithCB(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to reduce stock")
	}
	return nil
}

// CreateTransaction membuat transaksi baru
func CreateTransaction(userID uint, items []TransactionItem) (*models.Transaction, error) {
	if len(items) == 0 {
		return nil, errors.New("transaction must have at least one item")
	}

	var total float64
	var modelItems []models.TransactionItem

	for _, item := range items {
		product, err := GetProduct(item.ProductID)
		if err != nil {
			return nil, err
		}

		if product.Stock < item.Quantity {
			return nil, errors.New("not enough stock for product ID")
		}

		item.Total = float64(item.Quantity) * product.Price
		total += item.Total

		// Reduce stock via HTTP
		if err := ReduceStock(item.ProductID, item.Quantity); err != nil {
			return nil, err
		}

		modelItems = append(modelItems, models.TransactionItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Total:     item.Total,
		})
	}

	transaction := &models.Transaction{
		UserID: userID,
		Items:  modelItems,
		Total:  total,
	}

	if err := repository.CreateTransaction(transaction); err != nil {
		return nil, err
	}

	return transaction, nil
}

// GetTransactions mengambil semua transaksi
func GetTransactions() ([]models.Transaction, error) {
	return repository.GetTransactions()
}
