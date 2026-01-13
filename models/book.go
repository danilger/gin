// models/book.go
package models

// Book структура представляет книгу
// @Description Информация о книге
type Book struct {
	// ID книги (генерируется автоматически)
	ID string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	// Название книги
	Title string `json:"title" example:"The Go Programming Language"`
	// Автор книги
	Author string `json:"author" example:"Alan A. A. Donovan & Brian W. Kernighan"`
	// Год издания
	Year int `json:"year" example:"2015"`
}

// InMemoryStore - наше "хранилище" в памяти
type InMemoryStore struct {
	Books map[string]Book
}
