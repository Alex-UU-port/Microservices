package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// --- MinIO / RustFS (S3) для audit-логов ---
	// Конфиг через env, дефолты — для локальной разработки.
	integSvc, err := services.NewIntegrationService(
		getenv("MINIO_ENDPOINT", "localhost:9000"),
		getenv("MINIO_ACCESS_KEY", "minioadmin"),
		getenv("MINIO_SECRET_KEY", "minioadmin"),
		getenv("MINIO_BUCKET", "audit"),
		false, // useSSL=false для локального RustFS
	)
	if err != nil {
		log.Printf("WARN: minio init failed, audit will be stdout-only: %v", err)
	} else {
		utils.SetAuditSink(integSvc)
		log.Println("audit sink: s3 enabled")
	}

	// --- бизнес-логика и HTTP ---
	userSvc := services.NewInMemoryUserService()
	userHandler := handlers.NewUserHandler(userSvc)

	r := mux.NewRouter()
	r.Use(metrics.MetricsMiddleware)

	r.HandleFunc("/api/users", userHandler.GetAllUsers).Methods(http.MethodGet)
	r.HandleFunc("/api/users", userHandler.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	r.HandleFunc("/api/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/api/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	handler := utils.RateLimitMiddleware(r)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
