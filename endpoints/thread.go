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

func ThreadGetAll(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var threads []models.Thread
		if err := service.ThreadGetAll(database, &threads); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.Status(http.StatusInternalServerError)
				fmt.Println("Failed reading threads", err, err.Error())
				return
			}
		}
		ctx.JSON(http.StatusOK, threads)
	}
}

func ThreadCreateNew(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		// Validating query parameter
		var categoryId int64
		if parsedId, convErr := validateInt(ctx, "id", 64); convErr != nil {
			return
		} else {
			categoryId = parsedId
		}

		var body struct {
			Title    string `json:"thread_title"`
			Content  string `json:"post_content"`
			AuthorID int64  `json:"post_author_id"`
		}

		if err := ctx.BindJSON(&body); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		newThread := models.Thread{
			Title:      body.Title,
			CategoryID: categoryId,
		}
		newPost := models.Post{
			Content:  body.Content,
			ThreadID: newThread.ThreadID,
			AuthorID: body.AuthorID,
		}
		if err := service.ThreadCreateNew(database, &newThread, &newPost); err != nil {
			ctx.Status(http.StatusInternalServerError)
			fmt.Print(err.Error())
			return
		}
	}
}

func ThreadGetPosts(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var threadId int64
		if parsedId, convErr := validateInt(ctx, "tid", 64); convErr != nil {
			return
		} else {
			threadId = parsedId
		}

		var posts []models.Post

		if result := database.Model(&models.Post{}).Preload("Author").Preload("Thread").Order("post_id asc").Where("thread_id = ?", threadId).Find(&posts); result.Error != nil {
			ctx.Status(http.StatusInternalServerError)
			fmt.Println(result.Error, result.Error.Error())
			return
		}

		ctx.JSON(http.StatusOK, posts)
	}
}
