package main

import (
	"fmt"
	"maps"
)

func main() {
	mapa := make(map[string]int)

	mapa["peso"] = 80
	mapa["altura"] = 180

	fmt.Println(mapa)

	version1 := mapa["altura"] // acceder al valor de una clave
	fmt.Println(version1)

	_, ok := mapa["peso"] // verificar si una clave existe
	fmt.Println(ok)

	delete(mapa, "peso") // eliminar una clave
	fmt.Println(mapa)

	clear(mapa) // limpiar el mapa
	fmt.Println(mapa)

	newMap := map[string]int{"a": 1, "b": 2}
	newMap2 := map[string]int{"a": 1, "b": 2}

	//! fmt.Println(newMap == newMap2) // no se pueden comparar mapas directamente

	fmt.Println(maps.Equal(newMap, newMap2)) // comparar mapas con maps.Equal
}