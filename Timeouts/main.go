package main

import (
	"fmt"
	"time"
)

func main() {
	counter1 := make(chan string, 1)

	go func() {
		time.Sleep(2 * time.Second)
		counter1 <- "result 1"
	}()

	select {
		case result := <- counter1:
			fmt.Println(result)
		case <- time.After(1 * time.Second):
			fmt.Println("timeout")
	}

	counter2 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		counter2 <- "result 2"
	}()

	select {
		case result := <- counter1:
			fmt.Println(result)
		case <- time.After(3 * time.Second):
			fmt.Println("timeout")
	}
}
