package main

import "fmt"

func main() {
	jobs := make(chan int, 1)
	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}
