package v1

import (
	"github.com/go-chi/chi"
	"github.com/josuetorr/space/api/repo"
)

func NewV1Root(store *repo.Storer) *chi.Mux {
	r := chi.NewRouter()
	return r
}
