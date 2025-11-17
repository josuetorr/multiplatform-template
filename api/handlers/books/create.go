package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/josuetorr/space/api/internal/out"
	"github.com/josuetorr/space/api/types"
)

func CreateBookHandler(bookService types.BookService) out.Handler {
	return func(w http.ResponseWriter, r *http.Request) (*out.ApiResponse, *out.Err) {
		defer r.Body.Close()
		var dto types.CreateBookDto
		dec := json.NewDecoder(r.Body)
		dec.Decode(&dto)
		if err := bookService.Create(dto); err != nil {
			return nil, out.NewInternalError(err.Error())
		}
		return out.NewCreated(), nil
	}
}
