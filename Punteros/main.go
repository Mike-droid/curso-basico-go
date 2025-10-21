package main

import (
	"fmt"
)

// ******************
// El código de este archivo muestra cómo trabajar con punteros en Go.
// Esto es más eficiente para el uso de memoria y rendimiento.
// ***************+**

func modificarArreglo(arg *[5]int) {
	// Modificamos el valor del indice 0 del arreglo
	// Literalmente estamos accediendo al valor almacenado en la dirección de memoria del arreglo
	(*arg)[0] = 10
}

func main() {
	numeros := [5]int{1,2,3,4,5}
	fmt.Println(numeros)

	// Usamos '&' para pasar el puntero al arreglo
	// Literalmente estamos pasando la dirección de memoria del arreglo
	modificarArreglo(&numeros)
	fmt.Println(numeros)
}
