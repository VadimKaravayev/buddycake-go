package routes

import (
	"events-rest-app/models"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getHello(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"message": "Hello from Gin",
	})
}

func getEvents(ctx *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get events",
		})
		return
	}
	ctx.JSON(http.StatusOK, events)
}

func getEvent(ctx *gin.Context) {
	eventId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "failed to parse event id",
		})
		return
	}

	event, err := models.GetEventById(eventId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get event",
		})
		return
	}
	ctx.JSON(http.StatusOK, event)

}

func createEvent(ctx *gin.Context) {

	var event models.Event
	err := ctx.ShouldBindJSON(&event)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "failed to parse request body"})
		return
	}

	userId := ctx.GetInt64("userId")
	event.UserID = userId

	err = event.Save()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to save event",
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Created event",
		"event":   event,
	})
}

func updateEvent(ctx *gin.Context) {
	eventId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "failed to parse event id",
		})
		return
	}
	event, err := models.GetEventById(eventId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to get event",
		})
	}
	userId := ctx.GetInt64("userId")
	if event.UserID != userId {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized to update event",
		})
		return
	}

	var updatedEvent models.Event

	err = ctx.ShouldBindJSON(&updatedEvent)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "failed to parse request body",
		})
	}

	updatedEvent.ID = eventId
	err = updatedEvent.Update()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to save event",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Event updated successfully",
	})

}

func deleteEvent(ctx *gin.Context) {
	var param = ctx.Param("id")
	eventId, err := strconv.ParseInt(param, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("Failed to parse event id %s", param),
		})
		return
	}

	event, err := models.GetEventById(eventId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch event"})
		return
	}

	userId := ctx.GetInt64("userId")
	if event.UserID != userId {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized to delete event",
		})
		return
	}

	err = event.Delete()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("failed to delete event by id: %s", eventId)})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("event by id %s deleted successfully", eventId)})

}
