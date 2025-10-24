package main

import (
	"fmt"
	"time"
)

func main() {
	channel1 := make(chan string)
	channel2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		channel1 <- "message 1"
	}()

	go func() {
		time.Sleep(1 * time.Second)
		channel2 <- "message 2"
	}()

	for range 2 {
		select {
			case msg := <-channel1:
				fmt.Println(msg)
			case msg := <-channel2:
				fmt.Println(msg)
		}
	}
}
