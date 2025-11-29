package routes

import (
	"api-gateway/utils"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sony/gobreaker"
)

var cbProduct *gobreaker.CircuitBreaker

const (
	ProductServiceURL     = "http://localhost:8001"
	TransactionServiceURL = "http://localhost:8002"
	AuthServiceURL        = "http://localhost:8003"
)

func init() {
	cbProduct = gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:    "API_GW_ProductCB",
		Timeout: 10 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 5
		},
	})
}

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// =====================
	// 🔐 AUTH SERVICE
	// =====================
	r.POST("/register", proxyRequest(AuthServiceURL+"/register"))
	r.POST("/login", proxyRequest(AuthServiceURL+"/login"))

	// =====================
	// 🛍 PRODUCT SERVICE (Admin Only)
	// =====================
	admin := r.Group("/", utils.JWTAuthMiddleware(), utils.AdminOnly())
	{
		admin.POST("/categories", proxyRequest(ProductServiceURL+"/categories"))
		admin.POST("/products", proxyRequest(ProductServiceURL+"/products"))
	}

	// =====================
	// 🔑 Authenticated Users
	// =====================
	auth := r.Group("/", utils.JWTAuthMiddleware())
	{
		auth.GET("/categories", proxyRequest(ProductServiceURL+"/categories"))
		auth.GET("/products", proxyRequest(ProductServiceURL+"/products"))

		auth.POST("/transactions", proxyRequest(TransactionServiceURL+"/transactions"))
		auth.GET("/transactions", proxyRequest(TransactionServiceURL+"/transactions"))
	}

	// ⛽ Tambahkan kalau mau metrics API gateway
	// r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	return r
}

// ================================
// 🔥 Reverse Proxy Middleware
// ================================
func proxyRequest(targetURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		req, _ := http.NewRequest(c.Request.Method, targetURL, bytes.NewBuffer(body))
		for k, v := range c.Request.Header {
			req.Header[k] = v
		}

		// pilih CB sesuai host (simple)
		var cb *gobreaker.CircuitBreaker
		if strings.Contains(targetURL, "8001") {
			cb = cbProduct
		}
		// bisa tambahkan cbTransaction, cbAuth, dst.

		// jika ada cb, gunakan Execute
		if cb != nil {
			res, err := cb.Execute(func() (interface{}, error) {
				client := &http.Client{Timeout: 6 * time.Second}
				resp, err := client.Do(req)
				if err != nil {
					return nil, err
				}
				if resp.StatusCode >= 500 {
					body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
					resp.Body.Close()
					return nil, fmt.Errorf("upstream error: %s", string(body))
				}
				return resp, nil
			})
			if err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Upstream service unavailable (circuit open or error)"})
				return
			}
			resp := res.(*http.Response)
			defer resp.Body.Close()
			respBody, _ := io.ReadAll(resp.Body)
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
			return
		}

		// bila cb nil, fallback ke default client
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			c.JSON(503, gin.H{"error": "Service unavailable"})
			return
		}
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
	}
}
