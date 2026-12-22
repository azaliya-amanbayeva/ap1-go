package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

func main() {
	show(emptyFinder{}, 10)
}
