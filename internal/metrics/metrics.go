package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "flashsale",
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Buckets:   prometheus.DefBuckets,
	}, []string{"service", "method", "path", "status"})
	requestCount = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "flashsale",
		Subsystem: "http",
		Name:      "requests_total",
	}, []string{"service", "method", "path", "status"})
)

func Middleware(serviceName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(wrapped, r)
			status := strconv.Itoa(wrapped.status)
			requestDuration.WithLabelValues(serviceName, r.Method, r.URL.Path, status).Observe(time.Since(started).Seconds())
			requestCount.WithLabelValues(serviceName, r.Method, r.URL.Path, status).Inc()
		})
	}
}

func Handler() http.Handler {
	return promhttp.Handler()
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}
