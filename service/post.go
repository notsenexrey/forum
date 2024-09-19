package service

import (
	"gorm.io/gorm"
	"nahuy.life/forums/models"
)

func PostCreateNew(database *gorm.DB, post *models.Post) error {
	return database.Create(&post).Error
}
