package catalog

import (
	"errors"
	"fmt"
	"sync"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

type Catalog struct {
    mu    sync.RWMutex
    books []Book
    byID  map[int]int
}

func New() *Catalog {
	return &Catalog{byID: make(map[int]int)}
}

func (c *Catalog) Add(b Book) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return c.books[i], nil
}

func (c *Catalog) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.books)
}

func (c *Catalog) All() []Book {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil)

func (c *Catalog) Remove(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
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

func (c *Catalog) Update(id int, title string, year int) (Book, error) {
    c.mu.Lock()
    defer c.mu.Unlock()
    i, ok := c.byID[id]
    if !ok {
        return Book{}, ErrNotFound
    }
    c.books[i].Title = title
    c.books[i].Year = year
    return c.books[i], nil
}