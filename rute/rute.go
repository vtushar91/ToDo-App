package rute

import (
	"net/http"
	"os"
	"todo-app/control"
	"todo-app/utils"

	"github.com/gorilla/mux"
)

func Rute() http.Handler {
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://127.0.0.1:5500"
	}

	path := mux.NewRouter()

	// Apply CORS middleware globally
	path.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", frontendURL) // must match frontend
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

			// Handle preflight
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// Auth routes (no JWT required)
	path.HandleFunc("/register", control.CreateUser).Methods("POST", "OPTIONS")
	path.HandleFunc("/login", control.LoginUser).Methods("POST", "OPTIONS")
	path.HandleFunc("/refresh", control.RefreshTokenHandler).Methods("POST", "OPTIONS")

	// Task routes (JWT protected)
	task := path.PathPrefix("/task").Subrouter()
	task.Use(utils.JwtMiddleware) // JWT middleware
	task.HandleFunc("/create", control.CreateTask).Methods("POST", "OPTIONS")
	task.HandleFunc("/list", control.GetTask).Methods("GET", "OPTIONS")
	task.HandleFunc("/update", control.UpdateTask).Methods("PUT", "OPTIONS")
	task.HandleFunc("/mark", control.MarkTask).Methods("PUT", "OPTIONS")
	task.HandleFunc("/delete", control.DeleteTask).Methods("DELETE", "OPTIONS")

	return path
}
