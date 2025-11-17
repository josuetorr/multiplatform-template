package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/josuetorr/space/api/internal/out"
	"github.com/josuetorr/space/api/types"
)

type createBookResponse struct {
	Id types.Id `json:"id"`
}

func CreateBookHandler(bookService types.BooksService) out.Handler {
	return func(w http.ResponseWriter, r *http.Request) (*out.ApiResponse, *out.Err) {
		defer r.Body.Close()
		var dto types.CreateBookDto
		dec := json.NewDecoder(r.Body)
		dec.Decode(&dto)
		id, err := bookService.Create(dto)
		if err != nil {
			return nil, out.NewInternalError(err.Error())
		}
		return out.NewCreated(out.WithData(createBookResponse{id})), nil
	}
}
