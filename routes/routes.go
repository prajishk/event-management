package routes

import (
	"Course_Project/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    //Get all Events
	server.GET("/events/:id", getEvent) // Get Events by id i.e /events/1, /events/5

	authenticated := server.Group("/")
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", createEvent)                       //Create event
	authenticated.PUT("/events/:id", updateEvent)                    //Update event
	authenticated.DELETE("/events/:id", deleteEvent)                 //Delete event
	authenticated.POST("/events/:id/register", registerForEvent)     //Register user
	authenticated.DELETE("/events/:id/register", cancelRegistration) //Cancelling Registration

	server.POST("/signup", signup)
	server.POST("/login", login)
}
