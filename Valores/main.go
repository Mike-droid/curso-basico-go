package main

import "fmt"

func main() {
	numero := 10
	numero2 := 20
	fmt.Println(numero, numero2)

	numeroEntero := 100
	numeroDecimal := 10.5

	resultadoEntero := numeroEntero + int(numeroDecimal)
	fmt.Println(resultadoEntero)

	resultadoDecimal := float64(numeroEntero) + numeroDecimal
	fmt.Println(resultadoDecimal)

	nombre := "Miguel"
	apellido := "Reyes"
	edad := 26
	nombreCompleto := nombre + " " + apellido
	fmt.Println(nombreCompleto)

	fmt.Printf("Nombre: %s, Edad: %d \n", nombre, edad)
}