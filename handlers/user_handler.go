package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
)

// UserHandler инкапсулирует зависимости HTTP-слоя.
type UserHandler struct {
	svc services.UserService
}

// NewUserHandler создаёт хендлер с внедрённой зависимостью.
func NewUserHandler(svc services.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetAllUsers — GET /api/users
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users := h.svc.GetAll()
	respondJSON(w, http.StatusOK, users)
}

// GetUser — GET /api/users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid user id: must be integer")
		return
	}

	user, ok := h.svc.GetByID(id)
	if !ok {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// --- внутренние хелперы ---

// parseIDFromPath достаёт {id} из пути через mux.Vars и парсит в int.
func parseIDFromPath(r *http.Request) (int, error) {
	raw := mux.Vars(r)["id"]
	if raw == "" {
		return 0, errors.New("id is empty")
	}
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if id <= 0 {
		return 0, errors.New("id must be positive")
	}
	return id, nil
}

// respondJSON сериализует payload в JSON и пишет ответ с указанным статусом.
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Заголовки уже отправлены — просто логируем (логгер будет позже).
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

// respondError отдаёт ошибку в едином JSON-формате.
func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

// ссылка на models, чтобы импорт не был "unused"
var _ = models.User{}
