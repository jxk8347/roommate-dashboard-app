package main

import (
	"fmt"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("build/dist"))
	http.Handle("/", fs)

	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)

}
