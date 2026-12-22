package main

import "fmt"

func main() {
	ch1 := make(chan string)

	go func() {
		ch1 <- "ping"
	}()
	fmt.Println(<-ch1)

	ch2 := make(chan string, 1)
	ch2 <- "ping"
    fmt.Println(<-ch2)
}