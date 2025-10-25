package routes

import (
	"events-rest-app/models"
	"events-rest-app/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func signup(ctx *gin.Context) {
	var user models.User

	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "failed to parse data"})
		return
	}

	if err := user.Save(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to save user"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "user created successfully",
		"user": map[string]any{
			"id":    user.ID,
			"email": user.Email,
		},
	})
}

func login(ctx *gin.Context) {
	var user models.User

	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "failed to fetch user"})
		return
	}

	if err := user.ValidateCredentials(); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "user unauthorized"})
		return
	}
	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to generate token"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "login successful", "token": token})

}
