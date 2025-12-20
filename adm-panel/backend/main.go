package main

import (
	"backend/handlers"
	"backend/middleware"
	"backend/storage"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Инициализация хранилища
	storage := storage.NewMemoryStorage()

	// Инициализация обработчиков
	userHandler := handlers.NewUserHandler(storage)

	// Настройка маршрутизатора
	router := mux.NewRouter()

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// User routes
	api.HandleFunc("/users", userHandler.GetUsers).Methods("GET")
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	api.HandleFunc("/users/{id}", userHandler.GetUserByID).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE")

	// Health check
	api.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}).Methods("GET")

	// Настройка middleware
	router.Use(middleware.LoggingMiddleware)

	// CORS middleware
	handler := middleware.SetupCORS()(router)

	// Запуск сервера
	log.Println("Server starting on :8080")
	log.Println("API endpoints:")
	log.Println("  GET    /api/health")
	log.Println("  GET    /api/users")
	log.Println("  POST   /api/users")
	log.Println("  GET    /api/users/{id}")
	log.Println("  PUT    /api/users/{id}")
	log.Println("  DELETE /api/users/{id}")

	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
