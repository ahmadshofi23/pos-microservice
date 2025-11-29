package main

import (
	"api-gateway/routes"
	"log"
)

func main() {
	r := routes.SetupRouter()

	log.Println("API Gateway running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
