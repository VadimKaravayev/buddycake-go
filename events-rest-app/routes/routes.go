package routes

import (
	"events-rest-app/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.GET("/hello", getHello)
		api.GET("/events", getEvents)
		api.GET("/events/:id", getEvent)
		api.POST("/signup", signup)
		api.POST("/login", login)

		auth := api.Group("/")
		{
			auth.Use(middlewares.Authenticate)
			auth.POST("/events", createEvent)
			auth.PUT("/events/:id", updateEvent)
			auth.DELETE("/events/:id", deleteEvent)
			auth.POST("/events/:id/register", registerForEvent)
			auth.DELETE("/events/:id/register", cancelRegistration)
		}
	}

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
