package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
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

func CountChannels(ctx context.Context, books []Book, after, workers int, delay ...time.Duration) (int, error) {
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

				if len(delay) > 0 {
    				time.Sleep(delay[0])
				}

				if ctx.Err() != nil {
    				return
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

func CountMutex(books []Book, after, workers int) int {
	var (
		mu    sync.Mutex
		total int
		wg    sync.WaitGroup
	)
	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))

		wg.Add(1)

		go func(part []Book) {
			defer wg.Done()

			for _, b := range part {
				if b.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}

type Counts struct {
	After2000  int
	Before1970 int
}

func CountChannelsTwo(ctx context.Context, books []Book,
	workers int) (Counts, error) {
	jobs := make(chan Book)
	results := make(chan Counts)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				var result Counts
				if b.Year > 2000 {
					result.After2000 = 1
				}
				if b.Year < 1970 {
					result.Before1970 = 1
				}
				select {
				case results <- result:
				case <-ctx.Done():
					return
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
	var total Counts

	for r := range results {
		total.After2000 += r.After2000
		total.Before1970 += r.Before1970
	}
	return total, ctx.Err()
}

func CountChannelsLocal(ctx context.Context, books []Book,
    after, workers int) (int, error) {
    jobs := make(chan Book)
    results := make(chan int)
    var wg sync.WaitGroup

    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            local := 0
            for b := range jobs {
                if ctx.Err() != nil {
                    break
                }
                if b.Year > after {
                    local++
                }
            }
            results <- local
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