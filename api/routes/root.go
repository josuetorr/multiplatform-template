package routes

import (
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/josuetorr/space/api/repo"
	v1 "github.com/josuetorr/space/api/routes/v1"
	"github.com/josuetorr/space/api/storage"
	"github.com/josuetorr/space/api/types"
)

func Root(store *repo.Storer, storer storage.Storer, bookService types.BooksService) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Mount("/v1", v1.NewV1Root(store, bookService))
	return r
}
