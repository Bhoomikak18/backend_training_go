package main

import "fmt"

type User struct {
	Id   int
	Name string
}

func updateUserName(u *User) {
	u.Name = "Bob"
}

func main() {
	// Creating a User struct
	user := User{
		Id:   1,
		Name: "Alice",
	}

	fmt.Println("Before update:", user)

	// Passing the address of user to updateUserName function
	updateUserName(&user)

	fmt.Println("After update:", user)
}
