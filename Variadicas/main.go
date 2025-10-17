package main

import "fmt"

func suma(numeros ...int) int {
	fmt.Println(numeros, " ")
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	fmt.Println(total)
	return total
}

func main() {
	suma(1,2)
	suma(1,2,3,4,5)
	suma(10,20,30,40,50,60,70,80,90,100)

	numeros := []int{5,10,15,20}
	suma(numeros...)
}