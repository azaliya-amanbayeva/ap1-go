package main

import (
	"catalogserver/batch"
	"catalogserver/catalog"
	"encoding/json"
	"net/http"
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
    writeJSON(w, http.StatusOK, s.books.All())
}