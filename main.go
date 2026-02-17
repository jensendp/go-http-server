package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", requestHandler)
	fmt.Println("Starting server on :8080")

	http.ListenAndServe(":8080", nil)
}

func requestHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request:", r.Method, r.URL.Path)
}