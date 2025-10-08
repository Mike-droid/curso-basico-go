package main

import "fmt"

func main() {
	var arreglo [5]int
	fmt.Println(arreglo)

	arreglo[4] = 100
	fmt.Println(arreglo)
	fmt.Println(arreglo[4])

	arreglo2 := [5]int{1, 2, 3, 4, 5} // Slice de tamaño fijo
	fmt.Println("arreglo2", arreglo2)

	arreglo3 := [...]int{1, 2, 3, 4, 5, 6} // Slice de tamaño variable
	fmt.Println("arreglo3", arreglo3)

	for i := 0; i < len(arreglo3); i++ {
		fmt.Println("Posición", i, "Valor", arreglo3[i])
	}

	for i, valor := range arreglo3 {
		fmt.Println("Posición", i, "Valor", valor)
	}

	for _, valor := range arreglo3 {
		fmt.Println("Valor", valor)
	}
}