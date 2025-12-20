package handlers

import (
	"backend/models"
	"backend/storage"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	storage storage.UserStorage
}

func NewUserHandler(storage storage.UserStorage) *UserHandler {
	return &UserHandler{storage: storage}
}

// GetUsers возвращает всех пользователей
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.storage.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respondWithJSON(w, http.StatusOK, users)
}

// CreateUser создает нового пользователя
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var userReq models.UserRequest

	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if userReq.Email == "" || userReq.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	user := models.User{
		Email:    userReq.Email,
		Password: userReq.Password,
	}

	newUser, err := h.storage.Create(user)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, newUser)
}

// DeleteUser удаляет пользователя по ID
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.storage.Delete(id); err != nil {
		if err == storage.ErrUserNotFound {
			respondWithError(w, http.StatusNotFound, "User not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}

// GetUserByID возвращает пользователя по ID
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	user, err := h.storage.GetByID(id)
	if err != nil {
		if err == storage.ErrUserNotFound {
			respondWithError(w, http.StatusNotFound, "User not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

// UpdateUser обновляет данные пользователя
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var userReq models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if userReq.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required")
		return
	}

	// existingUser, err := h.storage.GetByID(id)
	// if err != nil{
	// 	if err == storage.ErrUserNotFound{
	// 		respondWithError(w, http.StatusNotFound, "user not found with id")
	// 	}else{
	// 		respondWithError(w, http.StatusInternalServerError, err.Error())
	// 	}
	// 	return
	// }

	updatedUser := models.User{
		ID:       id,
		Email:    userReq.Email,
		Password: userReq.Password,
	}

	err = h.storage.Update(id, updatedUser)
	if err != nil {
		if err == storage.ErrUserNotFound {
			respondWithError(w, http.StatusNotFound, "user not found with id")
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	updatedUserFromStorage, err := h.storage.GetByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, updatedUserFromStorage)

	// err = h.storage.Delete(id)
	// if err != nil {
	// 	respondWithError(w, http.StatusInternalServerError, err.Error())
	// 	return
	// }

	// newUser, err := h.storage.Create(updatedUser)
	// if err != nil {
	// 	respondWithError(w, http.StatusInternalServerError, err.Error())
	// 	return
	// }

	// respondWithJSON(w, http.StatusOK, newUser)
}

// Вспомогательные функции для ответов
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}
