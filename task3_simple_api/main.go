package main

// importing necessary packages
import (
	"encoding/json"
	"net/http"
)

// Handler function to greet user
func greetHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Guest"
	}

	// Creating response map
	response := map[string]string{
		"message": "Hello " + name,
	}

	// Setting response header and encoding response as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Main function to start the server
func main() {
	http.HandleFunc("/greet", greetHandler)
	http.ListenAndServe(":8080", nil)
}
