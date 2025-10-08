package main

import (
	"fmt"
	"time"
)

func main() {
	i := 3
	fmt.Println("Escribe", i, "como...")

	switch i {
		case 1:
			fmt.Println("Eres 1")
		case 2:
			fmt.Println("Eres 2")
		case 3:
			fmt.Println("Eres 3")
		default:
			fmt.Println("Desconocido")
	}

	switch time.Now().Weekday() {
		case time.Monday:
			fmt.Println("Lunes")
		case time.Tuesday:
			fmt.Println("Martes")
		case time.Wednesday:
			fmt.Println("Miercoles")
		case time.Thursday:
			fmt.Println("Jueves")
		case time.Friday:
			fmt.Println("Viernes")
		case time.Saturday:
			fmt.Println("Sabado")
		case time.Sunday:
			fmt.Println("Domingo")
		default:
			fmt.Println("Desconocido")
	}

	hora := time.Now()
	switch {
		case hora.Hour() < 12:
			fmt.Println("Buenos dias")
		case hora.Hour() < 18:
			fmt.Println("Buenas tardes")
		default:
			fmt.Println("Buenas noches")
	}
}