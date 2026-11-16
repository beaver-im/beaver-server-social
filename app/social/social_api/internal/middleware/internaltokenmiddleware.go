package middleware

import "net/http"

type InternalTokenMiddleware struct {
}

func NewInternalTokenMiddleware() *InternalTokenMiddleware {
	return &InternalTokenMiddleware{}
}

func (m *InternalTokenMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO generate middleware implement function, delete after code implementation

		// Passthrough to next handler if need
		next(w, r)
	}
}
