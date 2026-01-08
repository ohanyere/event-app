package routes

import (
	"event-api/middlewear"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.Engine) {
	api.GET("/events", GetEventsRoute)
	api.POST("/event", middlewear.ValidateRequest, CreateEventRoute)
	api.GET("/events/:id", GetEvent)

	

	api.PUT("/events/:id", updateEvent)
	api.DELETE("/events/:id", deleteEvent)
	api.POST("/sign-up", Signup)
	api.POST("/login", Login)
}
