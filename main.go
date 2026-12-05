package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"go-microservice/handlers"
	"go-microservice/services"
)

func main() {
	// Слой бизнес-логики
	userSvc := services.NewInMemoryUserService()

	// HTTP-слой
	userHandler := handlers.NewUserHandler(userSvc)

	// Роутинг
	r := mux.NewRouter()
	r.HandleFunc("/api/users", userHandler.GetAllUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods(http.MethodGet)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
