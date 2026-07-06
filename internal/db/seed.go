package db

import (
	"log"

	"PAWProjectMateuszPoradzisz/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	var count int64
	db.Model(&models.User{}).Where("role = ?", "admin").Count(&count)
	if count == 0 {
		hashed, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		admin := models.User{
			Username:     "admin",
			PasswordHash: string(hashed),
			Role:         "admin",
		}
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
		log.Println("Utworzono admina: admin/admin123")
	} else {
		log.Println("Admin już istnieje")
	}
	return nil
}
