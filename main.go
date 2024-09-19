package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"nahuy.life/forums/endpoints"
)

var database *gorm.DB

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed loading .env file", err)
	}
	if db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{}); err != nil {
		log.Fatal("Failed connecting to database", err)
	} else {
		database = db
	}
}

func main() {
	r := gin.Default()

	r.GET("/categories", endpoints.CategoryGetAll(database))
	rCategory := r.Group("/category")
	{
		rCategory.POST("", endpoints.CategoryCreateNew(database))
		rSelectedCategory := rCategory.Group("/:id")
		{
			rSelectedCategory.PUT("", endpoints.CategoryUpdateByID(database))
			rSelectedCategory.GET("", endpoints.CategoryGetByID(database))
			rSelectedCategory.GET("/thread", endpoints.CategoryGetThreads(database))
			rSelectedCategory.DELETE("", endpoints.CategoryHideByID(database))
		}
	}

	r.GET("/threads", endpoints.ThreadGetAll(database))
	rThread := r.Group("/thread")
	{
		rThread.POST("", endpoints.ThreadCreateNew(database))
		rSelectedThread := rThread.Group("/:tid")
		{
			rSelectedThread.GET("", endpoints.ThreadGetPosts(database))
		}
	}

	r.GET("/users", endpoints.UserGetAll(database))
	rUsers := r.Group("/user")
	{
		rUsers.GET("/:id", endpoints.UserGetByID(database))
		rUsers.POST("/register", endpoints.UserRegister(database))
	}

	r.Run(":8095")
}
