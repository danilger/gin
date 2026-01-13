package handlers

import (
	"my_app/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BookHandler struct {
	Store *models.InMemoryStore
}

func NewBookHandler() *BookHandler {
	return &BookHandler{
		Store: &models.InMemoryStore{
			Books: make(map[string]models.Book),
		},
	}
}

// GetAllBooks возвращает все книги
// @Summary Получить список всех книг
// @Description Получить список всех книг в хранилище
// @Tags books
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Успешный ответ"
// @Failure 500 {object} map[string]interface{} "Внутренняя ошибка сервера"
// @Router /books [get]
func (h *BookHandler) GetAllBooks(c *gin.Context) {
	books := make([]models.Book, 0, len(h.Store.Books))

	for _, book := range h.Store.Books {
		books = append(books, book)
	}

	c.JSON(http.StatusOK, gin.H{
		"books": books,
		"count": len(books),
	})
}

// GetBookByID возвращает книгу по ID
// @Summary Получить книгу по ID
// @Description Получить информацию о конкретной книге по её ID
// @Tags books
// @Accept json
// @Produce json
// @Param id path string true "ID книги"
// @Success 200 {object} models.Book "Успешный ответ"
// @Failure 404 {object} models.ErrorResponse "Книга не найдена"
// @Router /books/{id} [get]
func (h *BookHandler) GetBookById(c *gin.Context) {
	id := c.Param("id")

	book, exists := h.Store.Books[id]

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}

	c.JSON(http.StatusOK, book)
}

// CreateBook создает новую книгу
// @Summary Создать новую книгу
// @Description Добавить новую книгу в хранилище
// @Tags books
// @Accept json
// @Produce json
// @Param book body models.Book true "Данные книги"
// @Success 201 {object} map[string]interface{} "Книга успешно создана"
// @Failure 400 {object} map[string]interface{} "Неверные входные данные"
// @Router /books [post]
func (h *BookHandler) CreateBook(c *gin.Context) {
	var newBook models.Book

	if err := c.ShouldBindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input",
		})
		return
	}

	if newBook.Title == "" || newBook.Author == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"erro": "Title and author are required",
		})
		return
	}

	newBook.ID = uuid.New().String()

	h.Store.Books[newBook.ID] = newBook

	c.JSON(http.StatusCreated, gin.H{
		"message": "Book created successfully",
		"book":    newBook,
	})
}

// UpdateBook обновляет существующую книгу
// @Summary Обновить книгу
// @Description Обновить информацию о существующей книге
// @Tags books
// @Accept json
// @Produce json
// @Param id path string true "ID книги"
// @Param book body models.Book true "Обновленные данные книги"
// @Success 200 {object} map[string]interface{} "Книга успешно обновлена"
// @Failure 400 {object} map[string]interface{} "Неверные входные данные"
// @Failure 404 {object} map[string]interface{} "Книга не найдена"
// @Router /books/{id} [put]
func (h *BookHandler) UpdateBook(c *gin.Context) {
	id := c.Param("id")

	_, exists := h.Store.Books[id]

	if exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}

	var updateBook models.Book
	if err := c.ShouldBindJSON(&updateBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalidinput",
		})

		return
	}

	updateBook.ID = id
	h.Store.Books[id] = updateBook

	c.JSON(http.StatusOK, gin.H{
		"message": "Book updsated successfully",
		"book":    updateBook,
	})
}

// DeleteBook удаляет книгу
// @Summary Удалить книгу
// @Description Удалить книгу из хранилища
// @Tags books
// @Accept json
// @Produce json
// @Param id path string true "ID книги"
// @Success 200 {object} map[string]interface{} "Книга успешно удалена"
// @Failure 404 {object} map[string]interface{} "Книга не найдена"
// @Router /books/{id} [delete]
func (h *BookHandler) DeleteBook(c *gin.Context) {
	id := c.Param("id")

	_, exists := h.Store.Books[id]

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}

	delete(h.Store.Books, id)

	c.JSON(http.StatusOK, gin.H{
		"message": "Deleted",
	})
}

// HealthCheck проверяет состояние сервера
// @Summary Проверка здоровья сервера
// @Description Проверка состояния сервера и количества книг
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Сервер работает"
// @Router /health [get]
func (h *BookHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":      "ok",
		"books_count": len(h.Store.Books),
	})
}
