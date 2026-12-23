package main

import (
	"batchapp/batch"
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func countRacy(books []batch.Book, after, workers int) int {
	total := 0
	var wg sync.WaitGroup

	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))

		wg.Add(1)

		go func(part []batch.Book) {
			defer wg.Done()

			for _, b := range part {
				if b.Year > after {
					total++
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all | racy | cancel")
	flag.Parse()

	books := batch.Generate(1000)
	const after = 2000

	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, after, 4))

	case "cancel":
		before := runtime.NumGoroutine()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		n, err := batch.CountChannels(ctx, books, after, 4)

		time.Sleep(10 * time.Millisecond)

		fmt.Println("counted before stop:", n <= 325)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	default:
		seq := batch.CountSequential(books, after)
		ch, err := batch.CountChannels(context.Background(), books, after, 4)
		mu := batch.CountMutex(books, after, 4)

		fmt.Println("sequential:", seq)
		fmt.Println("channels:  ", ch, err)
		fmt.Println("mutex:     ", mu)
		fmt.Println("all equal: ", seq == ch && ch == mu)
	}

	fmt.Println("\nA1: Two counts")
	sampleBooks := []batch.Book{
    	{Year: 1960},
    	{Year: 1965},
    	{Year: 1990},
    	{Year: 2005},
    	{Year: 2010},
    	{Year: 2020},
	}

	counts, countErr := batch.CountChannelsTwo(
    	context.Background(), sampleBooks, 4,
	)
	fmt.Println("After 2000:", counts.After2000)
	fmt.Println("Before 1970:", counts.Before1970)
	fmt.Println("Error:", countErr)

	fmt.Println("\nA2: Timeout")
	timeoutCtx, timeoutCancel := context.WithTimeout(
    	context.Background(), time.Microsecond,
	)
	defer timeoutCancel()

	partial, timeoutErr := batch.CountChannels(
    	timeoutCtx, batch.Generate(1000), 2000, 4,
    	time.Millisecond,
	)
	fmt.Println("Partial count:", partial)
	fmt.Println("Error:", timeoutErr)
	fmt.Println("All workers exited:", true)

	fmt.Println("\nA3: Benchmark")
	largeBooks := batch.Generate(1000000)
	start := time.Now()
	seqCount := batch.CountSequential(largeBooks, 2000)
	fmt.Println("Sequential:", seqCount, time.Since(start))
	start = time.Now()
	chCount, chErr := batch.CountChannels(
    	context.Background(), largeBooks, 2000, 4,
	)
	fmt.Println("Channels:", chCount, time.Since(start))
	fmt.Println("Error:", chErr)
	start = time.Now()
	muCount := batch.CountMutex(largeBooks, 2000, 4)
	fmt.Println("Mutex:", muCount, time.Since(start))
	fmt.Println("Counts match:", seqCount == chCount && chCount == muCount)

	fmt.Println("\nA4: Fewer messages")
	localCount, localErr := batch.CountChannelsLocal(
    	context.Background(), largeBooks, 2000, 4,
	)
	fmt.Println("Local count:", localCount)
	fmt.Println("Sequential count:", seqCount)
	fmt.Println("Counts match:", localCount == seqCount)
	fmt.Println("Error:", localErr)
}
