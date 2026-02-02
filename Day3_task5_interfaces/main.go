package main

import "fmt"

// Create an interface called Greeter with a method Greet() string
type Greeter interface {
	Greet() string
}

// Creating a struct called Person with a field Name string
type Person struct {
	Name string
}

// Implementing the Greet method for Person struct
func (p Person) Greet() string {
	return "Hello, my name is " + p.Name
}

func main() {

	var g Greeter
	g = Person{Name: "Bhoomika "}
	fmt.Println(g.Greet())

}
