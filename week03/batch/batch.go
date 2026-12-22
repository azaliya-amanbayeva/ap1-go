package batch

import (
	"context"
	"fmt"
	"sync"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n)

	for i := range books {
		books[i] = Book{ID: i + 1, Title: fmt.Sprintf("Book %d", i+1), Year: 1950 + i%76}
	}
	return books
}

func CountSequential(books []Book, after int) int {
	n := 0

	for _, b := range books {
		if b.Year > after {
			n++
		}
	}
	return n
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	jobs := make(chan Book)
	results := make(chan int)

	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for b := range jobs {
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)

		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0

	for r := range results {
		total += r
	}
	return total, ctx.Err()
}
