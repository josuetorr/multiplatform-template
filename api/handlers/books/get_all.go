package handlers

import (
	"net/http"

	"github.com/josuetorr/space/api/internal/out"
	"github.com/josuetorr/space/api/types"
)

type getAllBooksReponse struct {
	Books []*types.BookDto `json:"books"`
}

func GetAllBooksHandler(booksService types.BooksService) out.Handler {
	return func(w http.ResponseWriter, r *http.Request) (*out.ApiResponse, *out.Err) {
		books, err := booksService.GetAll()
		if err != nil {
			return nil, out.NewInternalError(err.Error())
		}
		return out.NewOk(out.WithData(getAllBooksReponse{Books: books})), nil
	}
}
