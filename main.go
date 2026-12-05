package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"go-microservice/handlers"
	"go-microservice/services"
	// "go-microservice/utils" // раскомментируйте для проверки SafeGo
)

func main() {
	// --- ВРЕМЕННАЯ проверка SafeGo (раскомментировать, затем убрать) ---
	// utils.SafeGo(func() { panic("test panic: SafeGo should recover this") })
	// log.Println("after panic in goroutine: server still alive")

	userSvc := services.NewInMemoryUserService()
	userHandler := handlers.NewUserHandler(userSvc)

	r := mux.NewRouter()
	r.HandleFunc("/api/users", userHandler.GetAllUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users", userHandler.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
