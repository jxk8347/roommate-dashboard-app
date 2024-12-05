package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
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

	http.Handle("/", fs)

	http.HandleFunc("GET /api/users", getUsers)
	http.HandleFunc("GET /api/tasks", getTasks)
	http.HandleFunc("POST /api/task", postTask)
	http.HandleFunc("PUT /api/task", putTask)
	http.HandleFunc("DELETE /api/task", deleteTask)

	http.HandleFunc("GET /api/messages", getMessages)
	http.HandleFunc("POST /api/message", postMessage)
	http.HandleFunc("DELETE /api/message", deleteMessage)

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
	AssignedTo int    `json:"assignedTo"`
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
		var assignedTo int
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

	body, err := io.ReadAll(r.Body)
	fmt.Println(string(body))

	// Decode the JSON request
	var task Task
	err = json.Unmarshal(body, &task)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(task)

	// Insert the task into the database

	_, err = db.Exec("INSERT INTO tasks (task_name, urgency, assigned_to, deadline) VALUES (?, ?, ?, ?)", task.Name, task.Urgency, task.AssignedTo, task.Deadline)
}

func putTask(w http.ResponseWriter, r *http.Request) {
	fmt.Println("PUT /api/task", r.Body)

	body, err := io.ReadAll(r.Body)
	fmt.Println(string(body))

	// Decode the JSON request
	var task Task
	err = json.Unmarshal(body, &task)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(task)

	// Update the task in the database

	_, err = db.Exec("UPDATE tasks SET task_name = ?, urgency = ?, assigned_to = ?, deadline = ? WHERE id = ?", task.Name, task.Urgency, task.AssignedTo, task.Deadline, task.ID)
	if err != nil {
		fmt.Println(err)
	}
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	fmt.Println("DELETE /api/task", r.Body)

	body, err := io.ReadAll(r.Body)
	fmt.Println(string(body))

	// Decode the JSON request
	var task Task
	err = json.Unmarshal(body, &task)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(task)

	// Delete the task from the database

	_, err = db.Exec("DELETE FROM tasks WHERE id = ?", task.ID)
}

type Message struct {
	ID        int    `json:"id"`
	Sender    int    `json:"sender"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

func getMessages(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, sender_id, message, timestamp FROM messages")
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()

	var messages []Message

	for rows.Next() {
		var id int
		var sender int
		var message string
		var timestamp string

		err = rows.Scan(&id, &sender, &message, &timestamp)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(id, message)
		messages = append(messages, Message{id, sender, message, timestamp})
	}

	if err = rows.Err(); err != nil {
		fmt.Println(err)
	}

	data, err := json.Marshal(messages)
	if err != nil {
		fmt.Println(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(data))
}

func postMessage(w http.ResponseWriter, r *http.Request) {
	fmt.Println("POST /api/message", r.Body)

	body, err := io.ReadAll(r.Body)
	fmt.Println(string(body))

	// Decode the JSON request
	var message Message
	err = json.Unmarshal(body, &message)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(message)

	// Insert the message into the database

	_, err = db.Exec("INSERT INTO messages (sender_id, message, timestamp) VALUES (?, ?, ?)", message.Sender, message.Message, message.Timestamp)
	if err != nil {
		fmt.Println(err)
	}
}

func deleteMessage(w http.ResponseWriter, r *http.Request) {
	fmt.Println("DELETE /api/message", r.Body)

	body, err := io.ReadAll(r.Body)
	fmt.Println(string(body))

	// Decode the JSON request
	var message Message
	err = json.Unmarshal(body, &message)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(message)

	// Delete the message from the database

	_, err = db.Exec("DELETE FROM messages WHERE id = ?", message.ID)
	if err != nil {
		fmt.Println(err)
	}
}
