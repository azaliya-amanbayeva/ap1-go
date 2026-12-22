package batch

import "fmt"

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
