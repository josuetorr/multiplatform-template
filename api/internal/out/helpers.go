package out

type DataWithMessage struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type ResponseConfigurator func(*ApiResponse)

func WithMessage(message string) ResponseConfigurator {
	return func(ar *ApiResponse) {
		ar.Message = message
	}
}

func WithData(data any) ResponseConfigurator {
	return func(r *ApiResponse) {
		r.Data = data
	}
}
