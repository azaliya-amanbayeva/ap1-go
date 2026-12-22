package main

import (
	"catalogapp/catalog"
	"fmt"
)

func main() {
	books := []catalog.Book{
		{ID: 1, Title: "Learning Go", Year: 2024},
		{ID: 2, Title: "Let's Go", Year: 2022},
		{ID: 3, Title: "Go Basics", Year: 2022},
		{ID: 4, Title: "Concurrency in Go", Year: 2017},
	}
	counts := make(map[int]int)

	for _, b := range books {
		counts[b.Year]++
	}
	fmt.Println("Books from 2022:", counts[2022])
}
