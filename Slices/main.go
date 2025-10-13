package main

import (
	"fmt"
	"slices"
)

func main() {
	var arregloCadenas []string
	fmt.Println("datos:", "contenido:", arregloCadenas, "condición:", arregloCadenas == nil, "longitud:", len(arregloCadenas))

	arregloCadenas = make([]string, 3)
	arregloCadenas[0] = "a"
	arregloCadenas[1] = "b"
	arregloCadenas[2] = "c"
	fmt.Println("datos:", "contenido:", arregloCadenas, "condición:", arregloCadenas == nil, "longitud:", len(arregloCadenas))
	fmt.Println("dato específico:", arregloCadenas[1])

	arregloCadenas = append(arregloCadenas, "d") // puedo agregar más elementos aunque la longitud es de 3
	fmt.Println("datos:", "contenido:", arregloCadenas, "condición:", arregloCadenas == nil, "longitud:", len(arregloCadenas))

	arregloCadenas = append(arregloCadenas, "e", "f", "g") // puedo agregar más elementos aunque la longitud es de 3
	fmt.Println("datos:", "contenido:", arregloCadenas, "condición:", arregloCadenas == nil, "longitud:", len(arregloCadenas))

	// Slicing
	subArreglo := arregloCadenas[1:4] // desde el índice 1 hasta el índice 4 (sin incluir el 4)
	fmt.Println("subarreglo:", subArreglo)

	subArreglo2 := arregloCadenas[:3] // desde el inicio hasta el índice 3 (sin incluir el 3)
	fmt.Println("subarreglo2:", subArreglo2)

	subArreglo3 := arregloCadenas[2:] // desde el índice 2 hasta el final
	fmt.Println("subarreglo3:", subArreglo3)

	subArreglo4 := arregloCadenas[:] // desde el inicio hasta el final
	fmt.Println("subarreglo4:", subArreglo4)

	if !slices.Equal(subArreglo, subArreglo2) {
		fmt.Println("Los subarreglos no son iguales")
	} else {
		fmt.Println("Los subarreglos son iguales")
	}
}