package out

import "net/http"

type Status int

func (st Status) Code() int {
	return int(st)
}

func (st Status) Message() string {
	return http.StatusText(st.Code())
}

type ApiResponse struct {
	Status  Status
	Data    any
	Message string
}

func newResponse(status Status, cfgs []ResponseConfigurator) *ApiResponse {
	res := &ApiResponse{Status: status}
	for _, cfg := range cfgs {
		cfg(res)
	}
	return res
}

func NewOk(cfgs ...ResponseConfigurator) *ApiResponse {
	return newResponse(http.StatusOK, cfgs)
}

func NewCreated(cfgs ...ResponseConfigurator) *ApiResponse {
	return newResponse(http.StatusCreated, cfgs)
}

func NewAccepted(cfgs ...ResponseConfigurator) *ApiResponse {
	return newResponse(http.StatusAccepted, cfgs)
}

func NewNoContent(cfgs ...ResponseConfigurator) *ApiResponse {
	return newResponse(http.StatusNoContent, cfgs)
}
