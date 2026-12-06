package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func main() {
	// Слой бизнес-логики
	userSvc := services.NewInMemoryUserService()
	userHandler := handlers.NewUserHandler(userSvc)

	// Роутинг
	r := mux.NewRouter()

	// MetricsMiddleware через r.Use — срабатывает ПОСЛЕ матчинга роута,
	// поэтому mux.CurrentRoute(r) внутри возвращает валидный route
	// и endpoint-лейбл становится шаблоном ("/api/users/{id}"), а не "unknown".
	// r.Use должен вызываться ДО регистрации роутов.
	r.Use(metrics.MetricsMiddleware)

	r.HandleFunc("/api/users", userHandler.GetAllUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users", userHandler.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	// Снаружи mux остаётся только rate limit.
	// Порядок: rateLimit -> mux (внутри mux уже metrics -> handler).
	// 429 не попадёт в metrics — осознанный компромисс (шаблоны важнее).
	handler := utils.RateLimitMiddleware(r)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
