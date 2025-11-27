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

// /books -> GET, POST
func booksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// Read all
		json.NewEncoder(w).Encode(books)

	case http.MethodPost:
		// Create
		var b Book
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		b.ID = rand.Intn(1000000) // random ID
		books = append(books, b)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(b)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// /books/{id} -> GET, PUT, DELETE
func bookHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// Read one
		for _, b := range books {
			if b.ID == id {
				json.NewEncoder(w).Encode(b)
				return
			}
		}
		http.NotFound(w, r)

	case http.MethodPut:
		// Update
		var updated Book
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		for i, b := range books {
			if b.ID == id {
				updated.ID = b.ID // keep the same ID
				books[i] = updated
				json.NewEncoder(w).Encode(updated)
				return
			}
		}
		http.NotFound(w, r)

	case http.MethodDelete:
		// Delete
		for i, b := range books {
			if b.ID == id {
				books = append(books[:i], books[i+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		http.NotFound(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
