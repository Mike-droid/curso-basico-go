package main

import "fmt"

func valoresMultiples(nombre1, nombre2, apellido string) (map[string]string, map[string]string) {
	mapa1 := make(map[string]string)
	mapa2 := make(map[string]string)

	mapa1[nombre1] = apellido
	mapa2[nombre2] = apellido

	return mapa1, mapa2
}

func concatenarNombres(nombre1, nombre2 string) string {
	return nombre1 + " " + nombre2
}

func main() {
	nombre1 := "Miguel"
	nombre2 := "Angel"
	apellido := "Reyes"

	mapaPrimerNombre, mapaSegundoNombre := valoresMultiples(nombre1, nombre2, apellido)

	fmt.Println("Mapa del primer nombre:", mapaPrimerNombre)
	fmt.Println("Mapa del segundo nombre:", mapaSegundoNombre)

	_, nombre := valoresMultiples(nombre1, nombre2, apellido) // Ignorando el primer valor retornado
	fmt.Println(nombre)

	nombreCompleto := concatenarNombres(nombre1, nombre2)
	fmt.Println("Nombre completo:", nombreCompleto)
}