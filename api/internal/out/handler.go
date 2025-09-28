package out

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Handler func(http.ResponseWriter, *http.Request) (*ApiResponse, *Err)

type response struct {
	Message string `json:"message"`
	Result  any    `json:"result"`
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	jsonEnc := json.NewEncoder(w)
	w.Header().Add("Content-type", "application/json")
	res, err := h(w, r) // NOTE: does not recover from panic
	if err != nil {
		slog.Error(err.Error())
		w.WriteHeader(err.Status.Code())
		jsonEnc.Encode(err)
		return
	}
	w.WriteHeader(res.Status.Code())
	jsonEnc.Encode(response{Message: res.Message, Result: res.Data})
}
