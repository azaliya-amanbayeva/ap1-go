package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("Without WaitGroup:")

	for i := 1; i <= 5; i++ {
		go fmt.Println("hello", i)
	}
	fmt.Println("With WaitGroup:")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)

		go func(n int) {
			defer wg.Done()
			fmt.Println("hello", n)
		}(i)
	}
	wg.Wait()
	fmt.Println("All done")
}
