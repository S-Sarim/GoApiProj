package routes

import (
	"github.com/S-Sarim/GoApiProj/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEventByID)
	server.POST("/signup", Signup)
	server.POST("/login", Login)

	autheticated := server.Group("/")
	autheticated.Use(middlewares.AuthMiddleware)
	autheticated.POST("/events", createEvent)
	autheticated.PUT("/events/:id", updateEvent)
	autheticated.DELETE("/events/:id", deleteEvent)
	autheticated.POST("/events/:id/register", registerForEvent)
	autheticated.DELETE("/events/:id/register", cancelRegistration)
}
