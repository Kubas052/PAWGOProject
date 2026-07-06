package handlers

import (
	"net/http"
	"strconv"

	"PAWProjectMateuszPoradzisz/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BookInput struct {
	Title       string `json:"title" binding:"required" example:"Wiedźmin"`
	Author      string `json:"author" binding:"required" example:"Andrzej Sapkowski"`
	Description string `json:"description" example:"Pierwsze wydanie"`
}

type BookResponse struct {
	models.Book
	AvgRating float64 `json:"avg_rating"`
}

// CreateBook godoc
// @Summary      Dodaj nową książkę (tylko admin)
// @Tags         Books (Admin)
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        book body BookInput true "Dane książki"
// @Success      201  {object}  models.Book
// @Failure      400  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /books [post]
func CreateBook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")
		var input BookInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		book := models.Book{
			Title:       input.Title,
			Author:      input.Author,
			Description: input.Description,
			CreatedBy:   userID.(uint),
		}
		if err := db.Create(&book).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create book"})
			return
		}
		c.JSON(http.StatusCreated, book)
	}
}

// GetBooks godoc
// @Summary      Pobierz listę wszystkich książek
// @Tags         Books
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   BookResponse
// @Failure      500  {object}  map[string]interface{}
// @Router       /books [get]
func GetBooks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var books []models.Book
		if err := db.Preload("Ratings").Find(&books).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch books"})
			return
		}
		response := make([]BookResponse, len(books))
		for i, b := range books {
			response[i].Book = b
			if len(b.Ratings) > 0 {
				sum := 0
				for _, r := range b.Ratings {
					sum += r.Score
				}
				response[i].AvgRating = float64(sum) / float64(len(b.Ratings))
			} else {
				response[i].AvgRating = 0
			}
		}
		c.JSON(http.StatusOK, response)
	}
}

// GetBook godoc
// @Summary      Pobierz szczegóły książki
// @Tags         Books
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "ID książki"
// @Success      200  {object}  map[string]interface{}  "book, avg_rating"
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /books/{id} [get]
func GetBook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var book models.Book
		if err := db.Preload("Ratings").Preload("Creator").First(&book, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
			return
		}
		avg := 0.0
		if len(book.Ratings) > 0 {
			sum := 0
			for _, r := range book.Ratings {
				sum += r.Score
			}
			avg = float64(sum) / float64(len(book.Ratings))
		}
		c.JSON(http.StatusOK, gin.H{"book": book, "avg_rating": avg})
	}
}

// UpdateBook godoc
// @Summary      Aktualizuj książkę (tylko admin)
// @Tags         Books (Admin)
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int       true  "ID książki"
// @Param        book body      BookInput true  "Nowe dane"
// @Success      200  {object}  models.Book
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /books/{id} [put]
func UpdateBook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var input BookInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var book models.Book
		if err := db.First(&book, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
			return
		}
		book.Title = input.Title
		book.Author = input.Author
		book.Description = input.Description
		if err := db.Save(&book).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update"})
			return
		}
		c.JSON(http.StatusOK, book)
	}
}

// DeleteBook godoc
// @Summary      Usuń książkę (tylko admin) – kasuje też oceny
// @Tags         Books (Admin)
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "ID książki"
// @Success      204  "No Content"
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /books/{id} [delete]
func DeleteBook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if err := db.Where("book_id = ?", id).Delete(&models.Rating{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete ratings"})
			return
		}
		if err := db.Delete(&models.Book{}, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
			return
		}
		c.JSON(http.StatusNoContent, nil)
	}
}
