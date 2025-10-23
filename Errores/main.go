package main

import (
	"errors"
	"fmt"
)

var CoffeeError = fmt.Errorf("No more coffee")
var EnergyError = fmt.Errorf("No more energy")

func makeCoffee(args int) error {
	if args == 1 {
		return CoffeeError
	}
	if args == 3 {
		return fmt.Errorf("Making coffee... %w", EnergyError)
	}
	return nil
}

func main() {
	for i:= range 5 {
		if err := makeCoffee(i); err != nil {
			if errors.Is(err, CoffeeError) {
				fmt.Println("Need more coffee")
			}
			if errors.Is(err, EnergyError) {
				fmt.Println("Need more energy")
			}
			fmt.Printf("Unknown error: %s\n", err)
		}
		continue
	}
	fmt.Println("We have coffee!")
}
