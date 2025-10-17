package main

import "fmt"

// Factorial de un numero usando recursividad
func factorial(numero int)int {
	if numero == 0 {
		return 1
	}
	return numero * factorial(numero - 1)
}

func main(){
	numero := 5
	resultado := factorial(5)
	fmt.Printf("El factorial de %d es: %d", numero, resultado)

	// Otra forma de crear funciones
	var fibonacci func(num int) int

	fibonacci = func(n int) int {
		if n <= 1 {
			return n
		}
		return fibonacci(n-1) + fibonacci(n-2)
	}

	num := 7
	fmt.Printf("\nEl numero Fibonacci en la posicion %d es: %d\n", num, fibonacci(num))
}