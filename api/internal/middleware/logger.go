package middleware

import (
	"log"
	"net/http"
	"time"
)

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		start := time.Now()

		next.ServeHTTP(writer, req)

		log.Printf(
			"method=%s path=%s duration=%s",
			req.Method,
			req.URL.Path,
			time.Since(start),
		)
	})
}
