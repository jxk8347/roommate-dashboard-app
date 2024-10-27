package main

import (
	"database/sql"
	"fmt"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./database.db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	fs := http.FileServer(http.Dir("build/dist"))
	http.Handle("/", fs)

	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)

}
