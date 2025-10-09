package main

import (
	"koskuy/config"
	"koskuy/routes"
)

func main() {
	// Connect to the database
	config.ConnectDatabase()

	// Setup router
	r := routes.SetupRouter()

	// Run the server
	r.Run(":8080")
}
