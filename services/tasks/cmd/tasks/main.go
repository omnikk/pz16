package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var (
	mu    sync.RWMutex
	tasks = []Task{
		{ID: "t_001", Title: "Изучить Kubernetes", Done: false},
		{ID: "t_002", Title: "Настроить Deployment", Done: true},
	}
	nextID = 3
)

func main() {
	port := getenv("TASKS_PORT", "8082")

	mux := http.NewServeMux()

	// GET /health — используется readiness и liveness probe
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","time":"%s","hostname":"%s"}`,
			time.Now().UTC().Format(time.RFC3339), getenv("HOSTNAME", "unknown"))
	})

	// GET|POST /v1/tasks
	mux.HandleFunc("/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.RLock()
			defer mu.RUnlock()
			writeJSON(w, http.StatusOK, tasks)

		case http.MethodPost:
			var body struct {
				Title string `json:"title"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title required"})
				return
			}
			mu.Lock()
			t := Task{ID: fmt.Sprintf("t_%03d", nextID), Title: body.Title, Done: false}
			tasks = append(tasks, t)
			nextID++
			mu.Unlock()
			writeJSON(w, http.StatusCreated, t)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Printf("tasks service started on :%s | hostname=%s | auth=%s | log_level=%s",
		port, getenv("HOSTNAME", "unknown"),
		getenv("AUTH_BASE_URL", "not set"),
		getenv("LOG_LEVEL", "info"),
	)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
