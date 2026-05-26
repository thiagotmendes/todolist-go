package db

import "database/sql"

type Todo struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func CreateTodo(conn *sql.DB, title string) error {
	_, err := conn.Exec("INSERT INTO todos (title) VALUES (?)", title)

	return err
}

func ListTodos(conn *sql.DB) ([]Todo, error) {
	rows, err := conn.Query("SELECT id, title, done FROM todos")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var todos []Todo

	for rows.Next() {
		var t Todo
		var done int

		err := rows.Scan(&t.Id, &t.Title, &done)

		if err != nil {
			return nil, err
		}

		t.Done = done == 1
		todos = append(todos, t)
	}

	return todos, nil
}

func MarkDone(conn *sql.DB, id int) error {
	_, err := conn.Exec("UPDATE todos SET done = 1 WHERE id = ?", id)
	return err
}

func DeleteTodo(conn *sql.DB, id int) error {
	_, err := conn.Exec("DELETE FROM todos WHERE id = ?", id)
	return err
}
