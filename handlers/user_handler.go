package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
)

type UserHandler struct {
	svc services.UserService
}

func NewUserHandler(svc services.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// --- GET /api/users ---

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, h.svc.GetAll())
}

// --- GET /api/users/{id} ---

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, ok := h.svc.GetByID(id)
	if !ok {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}
	respondJSON(w, http.StatusOK, user)
}

// --- POST /api/users ---

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := decodeJSONBody(r, &user); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	saved, err := h.svc.Create(user)
	if err != nil {
		if errors.Is(err, services.ErrInvalidUser) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Асинхронно: audit log + уведомление (после присвоения ID)
	utils.SafeGo(func() { utils.LogUserAction("CREATE", saved.ID) })
	utils.SafeGo(func() { utils.SendNotification(saved.ID, "user created") })

	respondJSON(w, http.StatusCreated, saved)
}

// --- PUT /api/users/{id} ---

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User
	if err := decodeJSONBody(r, &user); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := h.svc.Update(id, user)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserNotFound):
			respondError(w, http.StatusNotFound, "user not found")
		case errors.Is(err, services.ErrInvalidUser):
			respondError(w, http.StatusBadRequest, err.Error())
		default:
			respondError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}

	// Асинхронно: audit log + уведомление
	utils.SafeGo(func() { utils.LogUserAction("UPDATE", updated.ID) })
	utils.SafeGo(func() { utils.SendNotification(updated.ID, "user updated") })

	respondJSON(w, http.StatusOK, updated)
}

// --- DELETE /api/users/{id} ---

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Delete(id); err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			respondError(w, http.StatusNotFound, "user not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Асинхронно: audit log + уведомление.
	// id берём из запроса — пользователя в хранилище уже нет.
	utils.SafeGo(func() { utils.LogUserAction("DELETE", id) })
	utils.SafeGo(func() { utils.SendNotification(id, "user deleted") })

	w.WriteHeader(http.StatusNoContent)
}

// --- хелперы ---

func parseIDFromPath(r *http.Request) (int, error) {
	raw := mux.Vars(r)["id"]
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid user id: must be integer")
	}
	if id <= 0 {
		return 0, fmt.Errorf("invalid user id: must be positive")
	}
	return id, nil
}

func decodeJSONBody(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		_ = err
	}
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}
