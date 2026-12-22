package main

import(
	"fmt"
    "sync"
    "batchapp/batch"
)

func main() {
	books := batch.Generate(1000)
    jobs := make(chan batch.Book)
    results := make(chan int)
    var wg sync.WaitGroup

    for w := 0; w < 4; w++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            for b := range jobs {
                if b.Year > 2000 {
                    results <- b.Year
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
            jobs <- b
        }
    }()
    counts := make(map[int]int)

    for year := range results {
        counts[year]++
    }

    for year := 2001; year <= 2025; year++ {
        fmt.Println(year, ":", counts[year])
    }
}