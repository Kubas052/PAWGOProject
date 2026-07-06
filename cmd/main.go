// @BasePath /api
package main

import (
	"log"

	"PAWProjectMateuszPoradzisz/internal/config"
	"PAWProjectMateuszPoradzisz/internal/db"
	"PAWProjectMateuszPoradzisz/internal/handlers"
	"PAWProjectMateuszPoradzisz/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "PAWProjectMateuszPoradzisz/internal/docs"
)

func main() {
	cfg := config.Load()
	database, err := db.Init(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := db.Seed(database); err != nil {
		log.Fatal("Failed to seed database:", err)
	}

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := r.Group("/api")
	{
		auth.POST("/register", handlers.Register(database))
		auth.POST("/login", handlers.Login(database))
	}

	protected := r.Group("/api")
	protected.Use(middleware.AuthRequired())
	{
		protected.GET("/books", handlers.GetBooks(database))
		protected.GET("/books/:id", handlers.GetBook(database))
		protected.POST("/books/:id/rate", handlers.RateBook(database))
		protected.GET("/books/:id/ratings", handlers.GetBookRatings(database))
	}

	admin := r.Group("/api")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		admin.POST("/books", handlers.CreateBook(database))
		admin.PUT("/books/:id", handlers.UpdateBook(database))
		admin.DELETE("/books/:id", handlers.DeleteBook(database))
	}

	log.Println("Serwer startuje na http://localhost:8080")
	log.Println("Swagger UI dostępny pod http://localhost:8080/swagger/index.html")
	r.Run(":8080")
}
