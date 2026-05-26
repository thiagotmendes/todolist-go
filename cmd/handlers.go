package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"todolist/db"
)

type handler struct {
	conn *sql.DB
}

func (h *handler) ListTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := db.ListTodos(h.conn)

	if err != nil {
		http.Error(w, "erro ao buscar todos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

func (h *handler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title string `json:"title"`
	}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil || input.Title == "" {
		http.Error(w, "Title é obrigatório", http.StatusBadRequest)
		return
	}

	err = db.CreateTodo(h.conn, input.Title)
	if err != nil {
		http.Error(w, "erro ao criar todo", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *handler) MarkDone(w http.ResponseWriter, r *http.Request) {
	// extrai o id da URL: /todos/1/done -> "1"
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	err = db.MarkDone(h.conn, id)
	if err != nil {
		http.Error(w, "erro ao atualizar todo", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}
