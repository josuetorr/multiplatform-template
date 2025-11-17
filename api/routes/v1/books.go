package v1

import (
	"github.com/go-chi/chi"
	handlers "github.com/josuetorr/space/api/handlers/books"
	"github.com/josuetorr/space/api/types"
)

func NewBooksRoot(bookService types.BooksService) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/", handlers.CreateBookHandler(bookService).ServeHTTP)
	r.Get("/", handlers.GetAllBooksHandler(bookService).ServeHTTP)
	return r
}
