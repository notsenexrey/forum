package endpoints

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"nahuy.life/forums/models"
	"nahuy.life/forums/service"
)

func UserGetAll(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var users []models.User
		if err := service.UserGetAll(database, &users); err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.Status(http.StatusInternalServerError)
				fmt.Println("Failed reading users", err, err.Error())
				return
			}
		}
		ctx.JSON(http.StatusOK, users)
	}
}

func UserRegister(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var body struct {
			Tag      string `json:"user_tag"`
			Username string `json:"user_name"`
		}
		if err := ctx.BindJSON(&body); err != nil {
			fmt.Println(err.Error())
			return
		}
		var existingUser models.User

		if err := service.UserGetByTag(database, &existingUser, body.Tag); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.Status(http.StatusInternalServerError)
			return
		}

		if existingUser.UserID != 0 {
			ctx.JSON(http.StatusConflict, map[string]string{
				"error": "Current tag is already taken by other user or reserved by system. Try another tag.",
			})
			return
		}

		newUser := models.User{
			Tag:      body.Tag,
			Username: body.Username,
		}
		if err := service.UserCreate(database, &newUser); err != nil {
			ctx.Status(http.StatusInternalServerError)
			return
		}
		ctx.JSON(http.StatusCreated, newUser)
	}
}

func UserGetByID(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var userId int64
		if parsedId, convErr := validateInt(ctx, "id", 64); convErr != nil {
			return
		} else {
			userId = parsedId
		}
		var user models.User
		if err := service.UserGetByID(database, &user, userId); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.Status(http.StatusNotFound)
			} else {
				ctx.Status(http.StatusInternalServerError)
			}
			return
		}
		ctx.JSON(http.StatusOK, user)
	}
}
