package middleware

import (
	"go-course-2/pkg/res"
	"net/http"
)

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		header := w.Header()
		header.Set("Access-Control-Allow-Origin", origin)
		header.Set("Access-Control-Allow-Credentials", "true")

		header.Set("Access-Control-Allow-Methods", "GET,PUT,POST,DELETE,HEAD,PATCH")
		header.Set("Access-Control-Allow-Headers", "authorization,content-type,content-lenth")
		header.Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			res.Json(w, nil, 200)
			return
		}
		next.ServeHTTP(w, r)
	})
}
