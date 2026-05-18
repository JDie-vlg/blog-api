package middleware

import "net/http"

//func ToMiddleware(fn func(http.HandlerFunc) http.HandlerFunc) func(handler http.Handler) http.Handler {
//
//	return func(next http.Handler) http.Handler {
//		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//			fn(func(w http.ResponseWriter, r *http.Request) {
//				next.ServeHTTP(w, r)
//			})(w, r)
//		})
//	}
//}

func ToMiddleware(fn func(http.HandlerFunc) http.HandlerFunc) func(handler http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fn(next.ServeHTTP)(w, r)
		})
	}
}
