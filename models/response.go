// models/response.go
package models

// CreateBookResponse структура для ответа при создании книги
type CreateBookResponse struct {
	Message string `json:"message" example:"Book created successfully"`
	Book    Book   `json:"book"`
}

// UpdateBookResponse структура для ответа при обновлении книги
type UpdateBookResponse struct {
	Message string `json:"message" example:"Book updated successfully"`
	Book    Book   `json:"book"`
}

// DeleteBookResponse структура для ответа при удалении книги
type DeleteBookResponse struct {
	Message string `json:"message" example:"Book deleted successfully"`
}

// ErrorResponse структура для ответа с ошибкой
type ErrorResponse struct {
	Error string `json:"error" example:"Book not found"`
}

// BooksListResponse структура для ответа со списком книг
type BooksListResponse struct {
	Books []Book `json:"books"`
	Count int    `json:"count" example:"3"`
}

// HealthCheckResponse структура для ответа health check
type HealthCheckResponse struct {
	Status     string `json:"status" example:"ok"`
	BooksCount int    `json:"books_count" example:"5"`
}
