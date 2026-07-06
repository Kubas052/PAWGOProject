package handlers

import (
	"net/http"
	"strconv"

	"PAWProjectMateuszPoradzisz/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RatingInput struct {
	Score int `json:"score" binding:"required,min=1,max=5" example:"5"`
}

// RateBook godoc
// @Summary      Oceń książkę (1-5)
// @Description  Jeśli użytkownik już ocenił, aktualizuje ocenę
// @Tags         Ratings
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id     path        int         true  "ID książki"
// @Param        rating body        RatingInput true  "Ocena"
// @Success      201    {object}    models.Rating  "nowa ocena"
// @Success      200    {object}    models.Rating  "zaktualizowana ocena"
// @Failure      400    {object}    map[string]interface{}
// @Failure      404    {object}    map[string]interface{}
// @Failure      500    {object}    map[string]interface{}
// @Router       /books/{id}/rate [post]
func RateBook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
			return
		}
		var input RatingInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var book models.Book
		if err := db.First(&book, bookID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
			return
		}
		var rating models.Rating
		err = db.Where("user_id = ? AND book_id = ?", userID, bookID).First(&rating).Error
		if err == gorm.ErrRecordNotFound {
			rating = models.Rating{
				UserID: userID.(uint),
				BookID: uint(bookID),
				Score:  input.Score,
			}
			if err := db.Create(&rating).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create rating"})
				return
			}
			c.JSON(http.StatusCreated, rating)
		} else if err == nil {
			rating.Score = input.Score
			if err := db.Save(&rating).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update rating"})
				return
			}
			c.JSON(http.StatusOK, rating)
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		}
	}
}

// GetBookRatings godoc
// @Summary      Pobierz wszystkie oceny książki
// @Tags         Ratings
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "ID książki"
// @Success      200  {array}   models.Rating
// @Failure      400  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /books/{id}/ratings [get]
func GetBookRatings(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		bookID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
			return
		}
		var ratings []models.Rating
		if err := db.Preload("User").Where("book_id = ?", bookID).Find(&ratings).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch ratings"})
			return
		}
		c.JSON(http.StatusOK, ratings)
	}
}
