package main

import (
	"net/http"

	"atulya.com/api/models"
	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	server.GET("/", getHandler)
	server.POST("/event", createEvent)
	server.Run(":8080")
}

func getHandler(context *gin.Context) {
	context.JSON(200, gin.H{
		"status": "Ok",
	})
}
func createEvent(context *gin.Context) {
	var event models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request data"})
	}

	event.Id = 1
	event.UserId = 199

	event.Save()
	context.JSON(http.StatusCreated, gin.H{"event": event})

}
