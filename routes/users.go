package routes

import (
	"fmt"
	"net/http"

	"atulya.com/api/models"
	"github.com/gin-gonic/gin"
)

func signUp(context *gin.Context) {

	var user models.User
	err := context.ShouldBindJSON(&user)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request data"})
		return
	}

	err = user.Save()
	fmt.Println("ERROR:", err)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to create an account. Try again latet"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"User": user})
}

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request data"})
		return
	}

	isUserValid := user.IsUserValid()

	if !isUserValid {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Credentials"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Successfully login"})

}
