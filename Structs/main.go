package main

import (
	"fmt"
)

// It's like Classes in other languages, but with some differences.
type Person struct {
	Name string
	Age  int
}

func newPerson(name string, age int) *Person {
	return &Person{
		Name: name,
		Age:  age,
	}
}

func main() {
	person := newPerson("John Doe", 30)
	fmt.Println(person)

	person2 := Person{
		Name: "Jane Doe",
		Age:  25,
	}
	fmt.Println(person2)
}
