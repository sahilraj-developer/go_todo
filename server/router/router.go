package router

import (
	"net/http"
	"todo/server/handlers"
	"todo/server/middleware"

	"github.com/gorilla/mux"
)

// New returns the top-level HTTP handler for the application.
func New() http.Handler {
	r := mux.NewRouter()

	// Task routes
	r.HandleFunc("/api/tasks", handlers.GetAllTask).Methods("GET")
	r.HandleFunc("/api/tasks", handlers.CreateTask).Methods("POST")
	r.HandleFunc("/api/tasks/{id}/complete", handlers.TaskComplete).Methods("PUT")
	r.HandleFunc("/api/tasks/{id}/undo", handlers.UndoTask).Methods("PUT")
	r.HandleFunc("/api/tasks/{id}", handlers.DeleteTask).Methods("DELETE")
	r.HandleFunc("/api/tasks/all", handlers.DeleteAllTask).Methods("DELETE")

	// Health check
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	}).Methods("GET")

	return middleware.Logging(r)
}
