package main

import "fmt"

func main() {
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}

	for rango := range 3 {
		fmt.Println(rango)
	}

	// Ambos tendrán el mismo resultado

	for {
		fmt.Println("Loop...")
		break
		// Sin el break sería un loop infinito
	}

	for valor := range 6 {
		if valor % 2 == 0 {
			continue
		}
		fmt.Println(valor)
	}
}