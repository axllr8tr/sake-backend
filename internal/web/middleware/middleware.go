// Pretty much stolen from https://github.com/dreamsofcode-io/nethttp/blob/main/middleware/middleware.go
package sake_middleware

import "net/http"

type Middleware func(next http.Handler) http.Handler

func Stack(middlewares ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		for _, middleware := range middlewares {
			next = middleware(next)
		}
		return next
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.WriteHeader(http.StatusUnauthorized)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
}

///

func JSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			next.ServeHTTP(w, r)
		},
	)
}
