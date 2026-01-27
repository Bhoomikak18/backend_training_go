package main

import "fmt"

// Function to calculate sum and difference of two integers
func calculate(a int, b int) (int, int) {
	sum := a + b
	difference := a - b
	return sum, difference
}

// Main function to take input and display results
func main() {
	// Declaring variables to hold input values
	var a, b int

	// Taking input from user
	fmt.Println("Enter the value of a: ")
	// Scanning input value for a
	fmt.Scan(&a)

	fmt.Println("Enter the value of b: ")
	// Scanning input value for b
	fmt.Scan(&b)

	// Calling calculate function and storing returned values
	sum, difference := calculate(a, b)

	// Displaying the results
	fmt.Println("Sum: ", sum)
	fmt.Println("Difference: ", difference)

}
