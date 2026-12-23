package main

import (
	"catalogserver/batch"
	"catalogserver/catalog"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"context"
    "time"
)

type server struct {
	books *catalog.Catalog
	batch []batch.Book
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}

func (s *server) listBooks(w http.ResponseWriter, r *http.Request) {
	books := s.books.All()
	if q := r.URL.Query().Get("year"); q != "" {
		year, err := strconv.Atoi(q)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid year")
			return
		}
		filtered := make([]catalog.Book, 0)
		for _, b := range books {
			if b.Year == year {
				filtered = append(filtered, b)
			}
		}
		books = filtered
	}
	writeJSON(w, http.StatusOK, books)
}

func (s *server) getBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}
	b, err := s.books.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *server) createBook(w http.ResponseWriter, r *http.Request) {
    var b catalog.Book
    if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.ID < 1 || b.Title == "" {
        writeError(w, http.StatusBadRequest, "send JSON with a positive id and a title")
        return
    }
    if b.Year < 1450 || b.Year > 2100 {
        writeError(w, http.StatusBadRequest, "year must be between 1450 and 2100")
        return
    }
    if err := s.books.Add(b); errors.Is(err, catalog.ErrDuplicateID) {
        writeError(w, http.StatusConflict, "a book with this id already exists")
        return
    }
    writeJSON(w, http.StatusCreated, b)
}

func (s *server) summary(w http.ResponseWriter, r *http.Request) {
    after := 2000
    if q := r.URL.Query().Get("after"); q != "" {
        n, err := strconv.Atoi(q)
        if err != nil {
            writeError(w, http.StatusBadRequest, "after must be a year")
            return
        }
        after = n
    }
    ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
    defer cancel()
    var delay time.Duration
    if r.URL.Query().Get("slow") == "true" {
        delay = 10 * time.Millisecond
    }
    count, err := batch.CountChannels(ctx, s.batch, after, 4, delay)
    if errors.Is(err, context.DeadlineExceeded) {
        writeError(w, http.StatusGatewayTimeout, "request timeout")
        return
    }
    if err != nil {
        writeError(w, http.StatusServiceUnavailable, "request cancelled")
        return
    }
    writeJSON(w, http.StatusOK, map[string]int{
        "after": after,
        "count": count,
        "total": len(s.batch),
    })
}

func newMux(s *server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/count", s.countBooks)
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /books", s.listBooks)
	mux.HandleFunc("GET /books/summary", s.summary)
	mux.HandleFunc("GET /books/{id}", s.getBook)
	mux.HandleFunc("POST /books", s.createBook)
	mux.HandleFunc("GET /not-found", notFound)
	mux.HandleFunc("DELETE /books/{id}", s.deleteBook)
	mux.HandleFunc("PUT /books/{id}", s.updateBook)
	return mux
}

func main() {
	s := &server{
		books: catalog.New(),
		batch: batch.Generate(1000),
	}
	s.books.Add(catalog.Book{
		ID:     1,
		Title:  "The Go Programming Language",
		Author: "Donovan & Kernighan",
		Year:   2015,
	})
	s.books.Add(catalog.Book{
		ID:     2,
		Title:  "Let's Go",
		Author: "Alex Edwards",
		Year:   2022,
	})
	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", logRequests(newMux(s))))
}

func (s *server) countBooks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{
		"count": s.books.Len(),
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
}

func (s *server) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := s.books.Remove(id); errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func logRequests(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        log.Printf("%s %s %v",
            r.Method,
            r.URL.Path,
            time.Since(start),
        )
    })
}

func (s *server) updateBook(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil || id <= 0 {
        writeError(w, http.StatusBadRequest, "invalid ID")
        return
    }
    var input struct {
        Title string `json:"title"`
        Year  int    `json:"year"`
    }
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON")
        return
    }
    if input.Title == "" || input.Year < 1450 || input.Year > 2100 {
        writeError(w, http.StatusBadRequest, "invalid title or year")
        return
    }
    b, err := s.books.Update(id, input.Title, input.Year)
    if errors.Is(err, catalog.ErrNotFound) {
        writeError(w, http.StatusNotFound, "book not found")
        return
    }
    writeJSON(w, http.StatusOK, b)
}