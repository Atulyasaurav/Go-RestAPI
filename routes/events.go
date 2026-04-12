package routes

import (
	"fmt"
	"net/http"
	"strconv"

	"atulya.com/api/models"
	"github.com/gin-gonic/gin"
)

func getEvents(context *gin.Context) {
	event, err := models.GetAllEvents()
	fmt.Println(event)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch events. Try again later!"})
		return
	}

	context.JSON(200, event)
}
func createEvent(context *gin.Context) {
	fmt.Println("Context:", context)
	var event models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request data"})
		return
	}
	fmt.Println("Event:", event)

	event.Id = 1
	event.UserId = 199

	err = event.Save()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch events. Try again latet"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"event": event})

}
func getEvent(context *gin.Context) {
	//eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse event id"})
		return
	}
	event, err := models.GetEventById(eventId)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch event"})
		return
	}

	context.JSON(http.StatusOK, event)

}
