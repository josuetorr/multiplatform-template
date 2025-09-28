package out

import (
	"fmt"
	"net/http"
)

type Err struct {
	Status Status `json:"status"`
	Reason string `json:"reason"`
}

func (e *Err) Error() string {
	return fmt.Sprintf("api.out.err: %s", e.Reason)
}

func NewBadRequest(r string) *Err {
	return &Err{
		Status: http.StatusBadRequest,
		Reason: r,
	}
}

func NewNotFound(r string) *Err {
	return &Err{
		Status: http.StatusNotFound,
		Reason: r,
	}
}

func NewInternalError(r string) *Err {
	return &Err{
		Status: http.StatusInternalServerError,
		Reason: r,
	}
}

func NewNotImplemented(r string) *Err {
	return &Err{
		Status: http.StatusNotImplemented,
		Reason: r,
	}
}
