package service

import (
	"gorm.io/gorm"
	"nahuy.life/forums/models"
)

func CategoryGetAll(database *gorm.DB, categories *[]models.Category) error {
	return database.Order("category_id asc").Find(&categories).Error
}

func CategoryCreateNew(database *gorm.DB, newCategory *models.Category) error {
	return database.Create(&newCategory).Error
}

func CategoryGetByID(database *gorm.DB, category *models.Category, categoryId int64) error {
	return database.First(&category, categoryId).Error
}

func CategoryUpdateByID(database *gorm.DB, category *models.Category) error {
	// todo: check if have to .Model(category struct)
	return database.Updates(&category).Error
}

func CategoryGetThreads(database *gorm.DB, threads *[]models.Thread, categoryId int64) error {
	return database.Where("category_id = ?", categoryId).Order("thread_id asc").Find(&threads).Error
}
