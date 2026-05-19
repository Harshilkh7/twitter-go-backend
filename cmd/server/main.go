package main

import (
	"fmt"
	"os"

	"twitter-go/config"
	"twitter-go/routes"
)

func main() {
	config.ConnectDB()

	r := routes.SetupRoutes()

	port := os.Getenv("PORT")

	fmt.Println("Server running on port", port)

	r.Run(":" + port)
}