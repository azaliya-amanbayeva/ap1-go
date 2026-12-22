package main

import (
	"catalogapp/catalog"
	"fmt"
)

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}
	return result
}

func main() {
	books := []catalog.Book{
		{ID: 1, Title: "Let's Go", Author: "Alex Edwards"},
		{ID: 2, Title: "Learning Go", Author: "Jon Bodner"},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards"},
	}
	grouped := byAuthor(books)

	for _, b := range grouped["Alex Edwards"] {
		fmt.Println(b.Title)
	}
}
