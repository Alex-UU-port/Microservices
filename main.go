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
	r.HandleFunc("/api/users", userHandler.GetAllUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users", userHandler.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	// Prometheus-скрейпер ходит раз в 15с — 1000 rps ему с запасом
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	// Порядок middleware: rateLimit -> metrics -> mux

	handler := utils.RateLimitMiddleware(metrics.MetricsMiddleware(r))

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
