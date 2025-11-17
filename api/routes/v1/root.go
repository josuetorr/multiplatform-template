package v1

import (
	"github.com/go-chi/chi"
	"github.com/josuetorr/space/api/repo"
	"github.com/josuetorr/space/api/types"
)

func NewV1Root(store *repo.Storer, bookService types.BooksService) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/books", NewBooksRoot(bookService).ServeHTTP)
	return r
}
