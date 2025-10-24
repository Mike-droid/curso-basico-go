package main

import "fmt"

func main() {
	messages := make(chan string)

	go func() {
		messages <- "Ping!"
	}()

	message := <-messages
	fmt.Println(message)

	go func() {
		messages <- "Pong!"
	}()

	message = <-messages
	fmt.Println(message)
}
