package main

import "github.com/gin-gonic/gin"

func main() {

	server := gin.Default()

	server.GET("/", getHandler)
	server.Run(":8080")
}

func getHandler(context *gin.Context) {
	context.JSON(200, gin.H{
		"status": "Ok",
	})
}
