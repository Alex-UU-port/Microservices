package utils

import (
	"net/http"

	"golang.org/x/time/rate"
)

// limiter — глобальный токен-бакет.
// 1000 rps — скорость восстановления, 5000 — burst (запас на всплеск).

var limiter = rate.NewLimiter(rate.Limit(1000), 5000)

// RateLimitMiddleware ограничивает входящий RPS.
// При превышении — 429 Too Many Requests в JSON.
// Ставится ПЕРВЫМ в цепочке middleware (до метрик и хендлеров),
// чтобы отсекать лишние запросы как можно раньше.
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Retry-After", "1") // клиенту: попробуй через 1 сек
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"too many requests"}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
