package main

import (
	"fmt"
	"time"
)

func worker(id int, tasks <- chan int, results chan int) {
	for i := range tasks {
		fmt.Printf("Worker %d: processing task %d\n", id, i)
		time.Sleep(time.Second)
		fmt.Println("worker", id, "task initiated", i)
		results <- i * 2
	}
}

func main() {
	const taskNum = 5

	tasks := make(chan int, taskNum)
	results := make(chan int, taskNum)

	for i := 1; i <= 3; i++ {
		go worker(i, tasks, results)
	}

	for i := 1; i <= taskNum; i++ {
		tasks <- i
	}

	close(tasks)

	for i := 1; i <= taskNum; i++ {
		<-results
	}
}
