package main

import (
	"Course_Project/db"
	"Course_Project/routes"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	// server.Run(":8081") //localhost:8080

	//Render on port defined by environment variable PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}

	server.Run(":" + port)
}
