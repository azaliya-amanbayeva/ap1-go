package catalog

import (
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

type Catalog struct {
	books []Book
	byID  map[int]int
}

func New() *Catalog {
	return &Catalog{byID: make(map[int]int)}
}

func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return c.books[i], nil
}

func (c *Catalog) Len() int {
	return len(c.books)
}

func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil)

func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("rename %d: %w", id, ErrNotFound)
	}
	c.books[i].Title = title
	return nil
}

func (c *Catalog) Search(q string) []Book {
	result := []Book{}
	q = strings.ToLower(q)
	for _, b := range c.books {
		if strings.Contains(strings.ToLower(b.Title), q) {
			result = append(result, b)
		}
	}
	return result
}

func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}
	c.books = append(c.books[:i], c.books[i+1:]...)
	delete(c.byID, id)
	for j := i; j < len(c.books); j++ {
		c.byID[c.books[j].ID] = j
	}
	return nil
}

type SliceCatalog struct {
	books []Book
}

func NewSliceCatalog(books []Book) *SliceCatalog {
	return &SliceCatalog{books: books}
}

func (s *SliceCatalog) FindByID(id int) (Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
}

var _ Finder = (*SliceCatalog)(nil)
