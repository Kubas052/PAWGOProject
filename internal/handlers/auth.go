package handlers

import (
	"net/http"

	"PAWProjectMateuszPoradzisz/internal/models"
	"PAWProjectMateuszPoradzisz/internal/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type RegisterInput struct {
	Username string `json:"username" binding:"required" example:"jan"`
	Password string `json:"password" binding:"required,min=6" example:"jan123"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required" example:"jan"`
	Password string `json:"password" binding:"required" example:"jan123"`
}

// Register godoc
// @Summary      Rejestracja nowego użytkownika
// @Description  Tworzy konto użytkownika z rolą 'user'
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        user body RegisterInput true "Dane rejestracyjne"
// @Success      201  {object}  map[string]interface{}  "id, username, role"
// @Failure      400  {object}  map[string]interface{}  "błąd walidacji"
// @Failure      500  {object}  map[string]interface{}  "błąd serwera"
// @Router       /register [post]
func Register(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input RegisterInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash password"})
			return
		}
		user := models.User{
			Username:     input.Username,
			PasswordHash: string(hashed),
			Role:         "user",
		}
		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "username already exists"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username, "role": user.Role})
	}
}

// Login godoc
// @Summary      Logowanie użytkownika
// @Description  Zwraca token JWT
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        user body LoginInput true "Dane logowania"
// @Success      200  {object}  map[string]interface{}  "token"
// @Failure      401  {object}  map[string]interface{}  "nieprawidłowe dane"
// @Failure      500  {object}  map[string]interface{}  "błąd serwera"
// @Router       /login [post]
func Login(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var user models.User
		if err := db.Where("username = ?", input.Username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		token, err := utils.GenerateToken(user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate token"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token})
	}
}
