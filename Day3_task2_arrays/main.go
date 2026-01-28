package main

import (
	"fmt"
)

func main() {
	// Creating an array of integers
	var numbers = [5]int{10, 20, 30, 40, 50}

	// Printing the array
	for _, value := range numbers {
		fmt.Println(value)
	}

	// Accessing an element by index
	fmt.Println("Element at index 2:", numbers[2])

	// Getting the length of the array
	numbers2 := [5]int{1, 2, 3, 4}
	fmt.Println("Length of numbers2 array:", len(numbers2))

	/* Here we can Observe the fixed size behavior of arrays in go. The array 'numbers2' is declared with a size of 5 but only initialized with 4 elements.
	   The length function still returns 5, indicating that the array has a fixed size regardless of the number of initialized elements.
	*/

}
