package main

import "fmt"

func sum(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

func divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

func sum2(a,b,c int) int {
	return a + b + c
}



func main() {
	result := sum(3, 5)
	fmt.Println("The sum is:", result)

	result = subtract(10, 4)
	fmt.Println("The difference is:", result)

	result = multiply(2, 6)
	fmt.Println("The product is:", result)

	result = divide(8, 2)
	fmt.Println("The quotient is:", result)

	result = divide(8, 0)
	fmt.Println("The quotient when dividing by zero is:", result)

	result = sum2(1,2,3)
	fmt.Println(result)

	var numero1, numero2 int

	fmt.Print("Ingrese el primer número: ")
	fmt.Scanln(&numero1)

	fmt.Print("Ingrese el segundo número: ")
	fmt.Scanln(&numero2)

	suma := sum(numero1, numero2)
	resta := subtract(numero1, numero2)
	multiplicacion := multiply(numero1, numero2)
	division := divide(numero1, numero2)

	fmt.Printf("La suma de %d y %d es: %d\n", numero1, numero2, suma)
	fmt.Printf("La resta de %d y %d es: %d\n", numero1, numero2, resta)
	fmt.Printf("La multiplicación de %d y %d es: %d\n", numero1, numero2, multiplicacion)
	fmt.Printf("La división de %d y %d es: %d\n", numero1, numero2, division)
}