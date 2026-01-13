package main

import (
	_ "my_app/docs"
	"my_app/handlers"
	"my_app/models"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Bookstore API
// @version 1.0
// @description Это простое CRUD API для управления книгами
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
// @schemes http

func main() {
	r := gin.Default()

	// Используем URL напрямую для doc.json
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	bookHandler := handlers.NewBookHandler()

	seedData(bookHandler)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", bookHandler.HealthCheck)

		books := v1.Group("/books")
		{
			books.GET("", bookHandler.GetAllBooks)
			books.GET("/:id", bookHandler.GetBookById)
			books.POST("", bookHandler.CreateBook)
			books.PUT("/:id", bookHandler.UpdateBook)
			books.DELETE("/:id", bookHandler.DeleteBook)
		}
	}

	r.Run(":8080")

}

func seedData(h *handlers.BookHandler) {
	h.Store.Books["1"] = models.Book{
		ID:     "1",
		Title:  "The GO Programming Language",
		Author: "Alan A. A. Donovan & Brian W. Kernighan",
	}

	h.Store.Books["2"] = models.Book{
		ID:     "2",
		Title:  "The JS Programming Language",
		Author: "Jalan A. A. Donovan & Brian W. Kernighan",
	}

	h.Store.Books["3"] = models.Book{
		ID:     "3",
		Title:  "The Rust Programming Language",
		Author: "Ralan A. A. Donovan & Brian W. Kernighan",
	}
}
