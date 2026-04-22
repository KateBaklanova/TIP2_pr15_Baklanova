package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func main() {
	port := os.Getenv("TASKS_PORT")
	if port == "" {
		port = "8082"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		tasks := []Task{
			{ID: "1", Title: "Task 1"},
			{ID: "2", Title: "Task 2"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)
	})

	log.Printf("Tasks service started on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
