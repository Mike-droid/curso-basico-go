package main

import (
	"fmt"
	"unicode/utf8"
)

// Para entender mejor este código, hay que saber que el paquete 'fmt'
// contiene la función Printf, y los formatos de salida disponibles.
// Documentación oficial -> https://pkg.go.dev/fmt

func main() {
	const saludoTailandes = "สวัสดี"

	fmt.Println("El saludo es:", saludoTailandes)
	fmt.Println("Longitud:", len(saludoTailandes))

	for _, r := range saludoTailandes {
		fmt.Printf("%#U", r)
	}
	fmt.Println()

	for i := 0; i < len(saludoTailandes); i++ {
		fmt.Printf("%x", saludoTailandes[i])
	}
	fmt.Println()

	fmt.Println("Longitud en caracteres:", utf8.RuneCountInString(saludoTailandes))
}
