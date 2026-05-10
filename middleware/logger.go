package middleware

import (
	"log"
	"net/http"
	"os"
	"time"
)

// wrappedWriter wraps an http.ResponseWriter so that we can read the statusCode after it is passed down
// the middleware chain.
type wrappedWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader wraps the base method.
func (ww *wrappedWriter) WriteHeader(statusCode int) {
	ww.statusCode = statusCode
	ww.ResponseWriter.WriteHeader(statusCode)
}

// Logger is a basic loggin middleware function that logs a message for every request.
func Logger(next http.Handler) http.Handler {
	requestLogger := log.New(os.Stdout, "New request: ", log.Ldate|log.Ltime)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &wrappedWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}
		next.ServeHTTP(ww, r)
		requestLogger.Println(ww.statusCode, r.Method, r.URL.Path, time.Since(start))
	})
}
