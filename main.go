package main

import (
	"Course_Project/db"
	"Course_Project/routes"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	server.GET("/", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{"message": "Event Management API is live on Render"})
	})

	routes.RegisterRoutes(server)

	// server.Run(":8081") //localhost:8080

	//Render on port defined by environment variable PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}

	server.Run(":" + port)
}
