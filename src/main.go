package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// --- Models ---

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Stats struct {
	Todos        int `json:"todos"`
	TodosDone    int `json:"todos_done"`
	Notes        int `json:"notes"`
	Uptime       int `json:"uptime_seconds"`
}

// --- Store ---

var (
	mu      sync.RWMutex
	todos   []Todo
	notes   []Note
	todoSeq int
	noteSeq int
	start   = time.Now()
)

func seed() {
	todos = []Todo{
		{ID: 1, Title: "Build a REST API in Go", Done: true, CreatedAt: time.Now().Add(-48 * time.Hour)},
		{ID: 2, Title: "Add React frontend", Done: true, CreatedAt: time.Now().Add(-24 * time.Hour)},
		{ID: 3, Title: "Deploy to Vercel", Done: false, CreatedAt: time.Now()},
	}
	notes = []Note{
		{ID: 1, Title: "Go Tips", Body: "Use sync.RWMutex for concurrent map access. Prefer table-driven tests.", Tags: []string{"go", "tips"}, CreatedAt: time.Now().Add(-72 * time.Hour), UpdatedAt: time.Now().Add(-72 * time.Hour)},
		{ID: 2, Title: "React Patterns", Body: "Custom hooks for data fetching. Avoid prop drilling with context.", Tags: []string{"react", "frontend"}, CreatedAt: time.Now().Add(-36 * time.Hour), UpdatedAt: time.Now().Add(-12 * time.Hour)},
	}
	todoSeq = 3
	noteSeq = 2
}

// --- Handlers ---

func cors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func jsonResp(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func handleTodos(w http.ResponseWriter, r *http.Request) {
	cors(w)
	if r.Method == http.MethodOptions { return }

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	// /api/todos or /api/todos/:id or /api/todos/:id/toggle

	switch {
	case len(parts) == 2 && r.Method == http.MethodGet:
		mu.RLock(); defer mu.RUnlock()
		jsonResp(w, 200, todos)

	case len(parts) == 2 && r.Method == http.MethodPost:
		var t Todo
		json.NewDecoder(r.Body).Decode(&t)
		mu.Lock(); defer mu.Unlock()
		todoSeq++
		t.ID = todoSeq; t.CreatedAt = time.Now()
		todos = append(todos, t)
		jsonResp(w, 201, t)

	case len(parts) == 3 && r.Method == http.MethodDelete:
		id, _ := strconv.Atoi(parts[2])
		mu.Lock(); defer mu.Unlock()
		for i, t := range todos {
			if t.ID == id { todos = append(todos[:i], todos[i+1:]...); jsonResp(w, 200, map[string]any{"ok": true}); return }
		}
		jsonResp(w, 404, map[string]any{"error": "not found"})

	case len(parts) == 4 && parts[3] == "toggle" && r.Method == http.MethodPatch:
		id, _ := strconv.Atoi(parts[2])
		mu.Lock(); defer mu.Unlock()
		for i := range todos {
			if todos[i].ID == id { todos[i].Done = !todos[i].Done; jsonResp(w, 200, todos[i]); return }
		}
		jsonResp(w, 404, map[string]any{"error": "not found"})

	default:
		jsonResp(w, 405, map[string]any{"error": "method not allowed"})
	}
}

func handleNotes(w http.ResponseWriter, r *http.Request) {
	cors(w)
	if r.Method == http.MethodOptions { return }

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	switch {
	case len(parts) == 2 && r.Method == http.MethodGet:
		mu.RLock(); defer mu.RUnlock()
		jsonResp(w, 200, notes)

	case len(parts) == 2 && r.Method == http.MethodPost:
		var n Note
		json.NewDecoder(r.Body).Decode(&n)
		mu.Lock(); defer mu.Unlock()
		noteSeq++
		n.ID = noteSeq; n.CreatedAt = time.Now(); n.UpdatedAt = time.Now()
		notes = append(notes, n)
		jsonResp(w, 201, n)

	case len(parts) == 3 && r.Method == http.MethodPut:
		id, _ := strconv.Atoi(parts[2])
		var updated Note
		json.NewDecoder(r.Body).Decode(&updated)
		mu.Lock(); defer mu.Unlock()
		for i := range notes {
			if notes[i].ID == id {
				updated.ID = id; updated.CreatedAt = notes[i].CreatedAt; updated.UpdatedAt = time.Now()
				notes[i] = updated; jsonResp(w, 200, notes[i]); return
			}
		}
		jsonResp(w, 404, map[string]any{"error": "not found"})

	case len(parts) == 3 && r.Method == http.MethodDelete:
		id, _ := strconv.Atoi(parts[2])
		mu.Lock(); defer mu.Unlock()
		for i, n := range notes {
			if n.ID == id { notes = append(notes[:i], notes[i+1:]...); jsonResp(w, 200, map[string]any{"ok": true}); return }
		}
		jsonResp(w, 404, map[string]any{"error": "not found"})

	default:
		jsonResp(w, 405, map[string]any{"error": "method not allowed"})
	}
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	cors(w)
	mu.RLock(); defer mu.RUnlock()
	done := 0
	for _, t := range todos { if t.Done { done++ } }
	jsonResp(w, 200, Stats{
		Todos: len(todos), TodosDone: done, Notes: len(notes),
		Uptime: int(time.Since(start).Seconds()),
	})
}

func main() {
	seed()
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }

	mux := http.NewServeMux()
	mux.HandleFunc("/api/todos", handleTodos)
	mux.HandleFunc("/api/todos/", handleTodos)
	mux.HandleFunc("/api/notes", handleNotes)
	mux.HandleFunc("/api/notes/", handleNotes)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		cors(w); jsonResp(w, 200, map[string]string{"status": "ok"})
	})

	fmt.Printf("FullForge API running on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
