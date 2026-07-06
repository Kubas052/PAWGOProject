package db

import (
	"PAWProjectMateuszPoradzisz/internal/config"
	"PAWProjectMateuszPoradzisz/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Init(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	err = db.AutoMigrate(&models.User{}, &models.Book{}, &models.Rating{})
	return db, err
}
