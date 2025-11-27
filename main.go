package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Book represents one item in our CRUD app
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}


var books []Book

// sends a JSON error response
func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// send a small JSON object with an "error" field
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": msg,
	})
}

func main() {
	// Seed - the random number generator for IDs
	rand.Seed(time.Now().UnixNano())

	// initial data
	books = []Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Alan Donovan"},
		{ID: 2, Title: "Clean Code", Author: "Robert C. Martin"},
	}

	// Routes
	http.HandleFunc("/books", booksHandler)  
	http.HandleFunc("/books/", bookHandler)

	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// booksHandler
func booksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// Return all books as JSON
		if err := json.NewEncoder(w).Encode(books); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encode books")
		}

	case http.MethodPost:
		// Create a new book
		var b Book
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		// Basic validation
		if strings.TrimSpace(b.Title) == "" || strings.TrimSpace(b.Author) == "" {
			writeError(w, http.StatusBadRequest, "title and author are required")
			return
		}

		// Assign random ID
		b.ID = rand.Intn(1_000_000)
		books = append(books, b)

		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(b); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encode created book")
		}

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed on /books")
	}
}

// bookHandler handles:
//   - GET    /books/{id} -> get one book
//   - PUT    /books/{id} -> update a book
//   - DELETE /books/{id} -> delete a book
func bookHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL: /books/123 -> "123"
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, "missing book id in URL")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid book id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		// Find and return one book
		for _, b := range books {
			if b.ID == id {
				if err := json.NewEncoder(w).Encode(b); err != nil {
					writeError(w, http.StatusInternalServerError, "failed to encode book")
				}
				return
			}
		}
		writeError(w, http.StatusNotFound, "book not found")

	case http.MethodPut:
		// Update an existing book
		var updated Book
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		// Basic validation
		if strings.TrimSpace(updated.Title) == "" || strings.TrimSpace(updated.Author) == "" {
			writeError(w, http.StatusBadRequest, "title and author are required")
			return
		}

		for i, b := range books {
			if b.ID == id {
				// Keep the same ID, update title/author
				updated.ID = b.ID
				books[i] = updated

				if err := json.NewEncoder(w).Encode(updated); err != nil {
					writeError(w, http.StatusInternalServerError, "failed to encode updated book")
				}
				return
			}
		}
		writeError(w, http.StatusNotFound, "book not found")

	case http.MethodDelete:
		// Delete a book
		for i, b := range books {
			if b.ID == id {
				// Remove element at index i
				books = append(books[:i], books[i+1:]...)
				w.WriteHeader(http.StatusNoContent) 
				return
			}
		}
		writeError(w, http.StatusNotFound, "book not found")

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed on /books/{id}")
	}
}