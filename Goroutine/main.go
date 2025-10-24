package main

import (
	"fmt"
	"time"
)

func function (from string) {
	for i := 0; i < 3; i++ {
		fmt.Println(from, ":", i)
	}
}

func main() {
	function("direct mode")

	go function("goroutine mode")

	go func(message string) {
		fmt.Println(message)
	}("sending message")

	time.Sleep(time.Second)
	fmt.Println("Finish")
}
