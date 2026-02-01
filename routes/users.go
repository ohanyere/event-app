package routes

import (
	"event-api/models"
	"event-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Signup(ctx *gin.Context) {
	var users models.User
	err := ctx.ShouldBindJSON(&users)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Bad request, please input  all fields ",
		})

		return
	}

	users.ID = 1


	err = users.SaveUser()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"ERROR": "could not save user to database",
		})

		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "user successfully  created",
		"user":   users,
	})
	
}

func Login(ctx *gin.Context){
	var users models.User

	err := ctx.ShouldBindJSON(&users)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Bad request, please input  all fields ",
		})

		return
	}

	err = users.ValidateUser()
		if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "could not authenticate user",
		})

		return
	}

	token, err := utils.GenerateToken(users.Email, users.ID)
		if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "could not authenticate user",
		})

		return
	}
	ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "user  successfully logedin",
			"token" : token,
		})
	
}
