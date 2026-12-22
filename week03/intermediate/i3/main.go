package main

import (
	"flag"
	"fmt"
	"sync"
)

func main() {
	racy := flag.Bool("racy", false, "Run without mutex")
	flag.Parse()

	var titles []string
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			title := fmt.Sprintf("Book %d", n)

			if *racy {
				titles = append(titles, title)
			} else {
				mu.Lock()
				titles = append(titles, title)
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("Total books:", len(titles))
}
