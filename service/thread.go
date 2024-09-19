package service

import (
	"gorm.io/gorm"
	"nahuy.life/forums/models"
)

func ThreadGetAll(database *gorm.DB, threads *[]models.Thread) error {
	return database.Order("thread_id asc").Find(&threads).Error
}

func ThreadCreateNew(database *gorm.DB, thread *models.Thread, post *models.Post) error {
	return database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&thread).Error; err != nil {
			return err
		}
		if err := PostCreateNew(tx, post); err != nil {
			return err
		}
		return nil
	})
}
