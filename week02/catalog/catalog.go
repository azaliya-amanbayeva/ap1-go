package catalog

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}
