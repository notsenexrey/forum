package service

import (
	"gorm.io/gorm"
	"nahuy.life/forums/models"
)

func UserCreate(database *gorm.DB, user *models.User) error {
	return database.Create(&user).Error
}

func UserGetAll(database *gorm.DB, users *[]models.User) error {
	return database.Order("user_id asc").Find(&users).Error
}

func UserGetByID(database *gorm.DB, user *models.User, id int64) error {
	return database.First(&user, id).Error
}

func UserGetByTag(database *gorm.DB, user *models.User, usertag string) error {
	return database.Where("user_tag = ?", usertag).First(&user).Error
}
