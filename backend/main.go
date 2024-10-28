package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	// Open the database
	var err error
	db, err = sql.Open("sqlite3", "./database.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	//db.Begin()

	fs := http.FileServer(http.Dir("build/dist"))

	http.Handle("GET /", fs)

	http.HandleFunc("GET /api/users", getUsers)
	http.HandleFunc("GET /api/tasks", getTasks)
	http.HandleFunc("POST /api/task", postTask)

	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)

}

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// TODO: Make this only respond with users in your group
	// TODO: Probably add some security, like JWT
	rows, err := db.Query("SELECT id, name FROM users")
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()

	var users []User

	// Add each user to the users slice
	for rows.Next() {
		var id int
		var name string

		err = rows.Scan(&id, &name)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(id, name)
		users = append(users, User{id, name})
	}

	if err = rows.Err(); err != nil {
		fmt.Println(err)
	}

	// Convert the users slice to JSON
	data, err := json.Marshal(users)
	if err != nil {
		fmt.Println(err)
	}

	// Send the JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(data))
}

type Task struct {
	ID         int    `json:"id"`
	Name       string `json:"task_name"`
	Urgency    string `json:"urgency"`
	AssignedTo string `json:"assignedTo"`
	Deadline   string `json:"due_date"`
}

func getTasks(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, task_name, urgency, assigned_to, deadline FROM tasks")
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var id int
		var name string
		var urgency string
		var assignedTo string
		var deadline string

		err = rows.Scan(&id, &name, &urgency, &assignedTo, &deadline)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(id, name)
		tasks = append(tasks, Task{id, name, urgency, assignedTo, deadline})
	}

	if err = rows.Err(); err != nil {
		fmt.Println(err)
	}

	data, err := json.Marshal(tasks)
	if err != nil {
		fmt.Println(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(data))
}

func postTask(w http.ResponseWriter, r *http.Request) {
	fmt.Println("POST /api/task", r.Body)
}
