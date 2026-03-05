package middleware

import (
	"log"
	"net/http"
	"time"
)

type APILog struct {
	timestamp time.Time
	level     string
	method    string
	path      string
	ip        string
	duration  int
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	res, err := r.ResponseWriter.Write(b)
	r.size += res

	return res, err
}

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rec, r)

		duration := time.Since(start)

		var level string
		if rec.statusCode >= 500 {
			level = "ERROR"
		} else if rec.statusCode >= 400 && rec.statusCode < 500 {
			level = "WARN"
		} else {
			level = "INFO"
		}

		log.Printf("[%s] %s %s - Status Code: %d, done in %dms\n",
			level,
			r.Method,
			r.URL.Path,
			rec.statusCode,
			duration.Milliseconds())
	})
}
