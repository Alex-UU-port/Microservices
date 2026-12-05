package metrics

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	// TotalRequests — счётчик запросов с разбивкой по методу, endpoint-шаблону и статусу
	// status нужен, чтобы видеть 2xx/4xx/5xx раздельно
	TotalRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests by method, endpoint and status.",
		},
		[]string{"method", "endpoint", "status"},
	)

	// RequestDuration — гистограмма latency
	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets, // 5ms .. 10s
		},
		[]string{"method", "endpoint"},
	)
)

func init() {
	prometheus.MustRegister(TotalRequests)
	prometheus.MustRegister(RequestDuration)
}

// statusRecorder перехватывает код ответа: стандартный http.ResponseWriter
// не даёт прочитать, что записал хендлер.
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.status = code
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wrote {
		r.status = http.StatusOK // если WriteHeader не вызван — неявно 200
		r.wrote = true
	}
	return r.ResponseWriter.Write(b)
}

// MetricsMiddleware собирает метрики по каждому запросу.

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		// endpoint — шаблон роута ("/api/users/{id}"), а не реальный путь
		endpoint := "unknown"
		if route := mux.CurrentRoute(r); route != nil {
			if tmpl, err := route.GetPathTemplate(); err == nil {
				endpoint = tmpl
			}
		}

		status := http.StatusText(rec.status) // "OK", "Not Found", "Created"...
		_ = status

		TotalRequests.WithLabelValues(
			r.Method,
			endpoint,
			itoa(rec.status),
		).Inc()

		RequestDuration.WithLabelValues(
			r.Method,
			endpoint,
		).Observe(time.Since(start).Seconds())
	})
}

// itoa — маленький хелпер
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [4]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
