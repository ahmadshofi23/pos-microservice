package main

import (
	"auth-service/database"
	"auth-service/routes"
)

func main() {
	database.ConnectDatabase()
	r := routes.SetupRouter()
	r.Run(":8003")
}
