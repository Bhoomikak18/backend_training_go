package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Id    int
	Name  string
	Email string
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// Creating sample users

	//User1 details
	User1 := User{
		Id:    1,
		Name:  "Alice",
		Email: "alice@example.com",
	}

	//User2 details
	User2 := User{
		Id:    2,
		Name:  "Bob",
		Email: "Bob@example.com",
	}

	// Creating a slice of users
	users := []User{User1, User2}

	// Setting response type to JSON
	w.Header().Set("Content-Type", "application/json")

	// Send API response
	json.NewEncoder(w).Encode(users)

}

func main() {
	http.HandleFunc("/users", getUsers)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)
}
