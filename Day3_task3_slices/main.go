package main

import "fmt"

func main() {
	// Creating a slice of strings for user names
	users := []string{"Akash", "Bhoomika", "Chitra", "Dinesh"}
	fmt.Println("User names slice:", users)

	// Appending new names dynamically to the slice
	users = append(users, "Esha", "Ganavi")
	fmt.Println("Updated user names slice:", users)

	// Remove an element from the slice (removing "Chitra" at index 2)
	users = append(users[:2], users[3:]...)
	fmt.Println("After removing 'Chitra':", users)
	/* Here we can observe the dynamic nature of slices in Go. The slice 'users' can grow and shrink in size as we append new elements or remove existing ones.*/

	// Final slice and its length
	fmt.Println("Final user names slice:", users)
	fmt.Println("Length of final slice:", len(users))
}
