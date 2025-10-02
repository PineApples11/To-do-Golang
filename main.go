package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

// Todo represents a task item
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// TodoStore manages our todos in memory
type TodoStore struct {
	todos  map[int]Todo
	nextID int
	mu     sync.RWMutex
}

// Global store instance
var store = &TodoStore{
	todos:  make(map[int]Todo),
	nextID: 1,
}

// Health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"message": "Todo API is running!",
	})
}

// Get all todos
func getTodosHandler(w http.ResponseWriter, r *http.Request) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	todos := make([]Todo, 0, len(store.todos))
	for _, todo := range store.todos {
		todos = append(todos, todo)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

// Create a new todo
func createTodoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newTodo struct {
		Title string `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&newTodo); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if newTodo.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	store.mu.Lock()
	todo := Todo{
		ID:        store.nextID,
		Title:     newTodo.Title,
		Completed: false,
	}
	store.todos[store.nextID] = todo
	store.nextID++
	store.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

// Delete a todo
func deleteTodoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from URL path
	idStr := r.URL.Path[len("/todos/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	if _, exists := store.todos[id]; !exists {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	delete(store.todos, id)
	w.WriteHeader(http.StatusNoContent)
}

// Router function to handle /todos routes
func todosRouter(w http.ResponseWriter, r *http.Request) {
	// Handle /todos (list and create)
	if r.URL.Path == "/todos" {
		switch r.Method {
		case http.MethodGet:
			getTodosHandler(w, r)
		case http.MethodPost:
			createTodoHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	// Handle /todos/{id} (delete)
	if len(r.URL.Path) > len("/todos/") {
		if r.Method == http.MethodDelete {
			deleteTodoHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	http.Error(w, "Not found", http.StatusNotFound)
}

func main() {
	// Add some sample todos
	store.todos[1] = Todo{ID: 1, Title: "Learn Go basics", Completed: true}
	store.todos[2] = Todo{ID: 2, Title: "Build REST API", Completed: false}
	store.todos[3] = Todo{ID: 3, Title: "Complete capstone project", Completed: false}
	store.nextID = 4

	// Set up routes
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/todos", todosRouter)
	http.HandleFunc("/todos/", todosRouter)

	port := ":8080"
	fmt.Printf("🚀 Todo API Server starting on http://localhost%s\n", port)
	fmt.Println("📝 Endpoints available:")
	fmt.Println("   GET    /health          - Health check")
	fmt.Println("   GET    /todos           - Get all todos")
	fmt.Println("   POST   /todos           - Create new todo")
	fmt.Println("   DELETE /todos/{id}      - Delete a todo")
	fmt.Println("\nPress Ctrl+C to stop the server")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}