package main

import (
	"fmt"
	"log"
	"net/http"
)

func greetHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("/greet API was called")

	_, err := fmt.Fprintln(w, "Hello, welcome to our API!")
	if err != nil {
		log.Println("Error while sending response:", err)
	}
}

func main() {
	http.HandleFunc("/greet", greetHandler)
	log.Println("Starting server on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Println("Server Failed to start: ", err)
	}
}
