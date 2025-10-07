package main

import "fmt"

func main() {
	nombre := "Mike"
	edad := 26

	if nombre == "Mike" {
		fmt.Println("Hola Mike")
	} else {
		fmt.Println("No eres Mike")
	}

	if edad >= 18 {
		fmt.Println("Eres mayor de edad")
	} else {
		fmt.Println("Eres menor de edad")
	}

	if edad % 2 == 0 {
		fmt.Println("Tu edad es par")
	} else {
		fmt.Println("Tu edad es impar")
	}
}