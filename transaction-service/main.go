package main

import (
	"log"
	"transaction-service/database"
	"transaction-service/routes"
)

func main() {
	database.ConnectDatabase() // connect to local DB (gorm)

	r := routes.SetupRouter()
	log.Println("Transaction Service running on :8082")
	if err := r.Run(":8002"); err != nil {
		log.Fatal(err)
	}
}
