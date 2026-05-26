package main

import (
	"fmt"
	"log"
	"net/http"
	"todolist/db"
)

func main() {
	conn, err := db.Connect("todolist.db")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	err = db.Migrate(conn)
	if err != nil {
		log.Fatal(err)
	}

	h := &handler{conn: conn}

	http.HandleFunc("/todos", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListTodos(w, r)
		case http.MethodPost:
			h.CreateTodo(w, r)
		default:
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/todos/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			h.MarkDone(w, r)
		} else {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		}
	}))

	fmt.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
