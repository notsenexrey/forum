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

func CategoryGetAll(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var categories []models.Category

		if err := service.CategoryGetAll(database, &categories); err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.Status(http.StatusInternalServerError)
				fmt.Println("Failed reading categories", err, err.Error())
				return
			}
		}
		ctx.JSON(http.StatusOK, categories)
	}
}

func CategoryCreateNew(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var body struct {
			Title       string `json:"category_title"`
			Description string `json:"category_description"`
		}
		if err := ctx.BindJSON(&body); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}
		newCategory := models.Category{
			Title:       body.Title,
			Description: body.Description,
		}

		if err := service.CategoryCreateNew(database, &newCategory); err != nil {
			ctx.Status(http.StatusInternalServerError)
			fmt.Println(err, err.Error())
		} else {
			ctx.JSON(http.StatusCreated, newCategory)
		}
	}
}

func CategoryGetByID(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var categoryId int64
		if parsedId, convErr := validateInt(ctx, "id", 64); convErr != nil {
			return
		} else {
			categoryId = parsedId
		}

		var category models.Category
		if err := service.CategoryGetByID(database, &category, categoryId); err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.Status(http.StatusInternalServerError)
				fmt.Println("Failed reading category", category)
				return
			}
		}
		ctx.JSON(http.StatusOK, category)
	}
}

func CategoryUpdateByID(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		// Validating query parameter
		var categoryId int64
		if parsedId, convErr := validateInt(ctx, "id", 64); convErr != nil {
			return
		} else {
			categoryId = parsedId
		}
		var category models.Category
		if err := ctx.BindJSON(&category); err != nil {
			return
		}
		category.CategoryID = categoryId
		if err := service.CategoryUpdateByID(database, &category); err != nil {
			ctx.Status(http.StatusInternalServerError)
			fmt.Println(err.Error(), category)
			return
		}
		ctx.Status(200)
	}
}

func CategoryHideByID(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		// Validating query parameter
		var categoryId int64
		if parsedId, convErr := validateInt(ctx, "id", 64); convErr != nil {
			return
		} else {
			categoryId = parsedId
		}

		targetCategory := models.Category{CategoryID: categoryId, IsHidden: true}
		result := database.Model(&models.Category{}).Where("category_id = ?", targetCategory.CategoryID).Update("category_hidden", targetCategory.IsHidden)
		if result.Error != nil {
			ctx.Status(http.StatusInternalServerError)
			fmt.Println(result.Error, result.Error.Error())
			return
		}
		fmt.Println(result.RowsAffected)
		if result.RowsAffected > 0 {
			ctx.Status(http.StatusOK)
		} else {
			ctx.Status(http.StatusGone)
		}
	}
}

func CategoryGetThreads(database *gorm.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		// Validating query parameter
		var categoryId int64
		if parsedId, convErr := validateInt(ctx, "id", 64); convErr != nil {
			return
		} else {
			categoryId = parsedId
		}
		var threads []models.Thread
		if err := service.CategoryGetThreads(database, &threads, categoryId); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.Status(http.StatusInternalServerError)
				fmt.Println("Failed reading threads", err, err.Error())
				return
			}
		}
		ctx.JSON(http.StatusOK, threads)
	}
}
