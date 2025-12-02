package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
)

type Item struct {
	Name     string  `json:"itemName"`
	Category string  `json:"itemCategory"`
	Quantity int     `json:"itemQuantity"`
	Price    float64 `json:"itemPrice"`
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Explicit parsing of form data
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Error parsing form: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Convert quantity to int
	quantity, err := strconv.Atoi(r.FormValue("itemQuantity"))
	if err != nil {
		http.Error(w, "Error parsing quantity: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert price to float64
	price, err := strconv.ParseFloat(r.FormValue("itemPrice"), 64)
	if err != nil {
		http.Error(w, "Error parsing price: "+err.Error(), http.StatusInternalServerError)
		return
	}

	item := Item{
		Name:     r.FormValue("itemName"),
		Category: r.FormValue("itemCategory"),
		Quantity: quantity,
		Price:    price,
	}

	fmt.Printf("Received item: %+v\n", item)

	// Ensure data directory exists
	if err := os.MkdirAll("data", 0755); err != nil {
		http.Error(w, "Error creating data directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Save item to file
	file, err := os.OpenFile("data/items.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		http.Error(w, "Error opening file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Write item as JSON newline (NDJSON format)
	itemData, err := json.Marshal(item)
	if err != nil {
		http.Error(w, "Error marshaling item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Write newline for readability
	if _, err = file.WriteString(string(itemData) + "\n"); err != nil {
		http.Error(w, "Error writing to file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Respond with JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Item saved successfully",
		"item":    item,
	})
}

// Function to read items from file into a slice (handles NDJSON)
func readItems() ([]Item, error) {
	file, err := os.Open("data/items.json")
	if errors.Is(err, os.ErrNotExist) {
		// No file yet, return empty slice
		return []Item{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var items []Item
	decoder := json.NewDecoder(file)
	for {
		var item Item
		if err := decoder.Decode(&item); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// Overwrite file with provided items in NDJSON format
func writeItems(items []Item) error {
	if err := os.MkdirAll("data", 0755); err != nil {
		return err
	}
	file, err := os.Create("data/items.json")
	if err != nil {
		return err
	}
	defer file.Close()

	for _, item := range items {
		itemData, err := json.Marshal(item)
		if err != nil {
			return err
		}
		if _, err := file.WriteString(string(itemData) + "\n"); err != nil {
			return err
		}
	}
	return nil
}

// Function to support CRUD operations
func itemHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := readItems()
		if err != nil {
			http.Error(w, "Error reading items: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
		return

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		idx, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		items, err := readItems()
		if err != nil {
			http.Error(w, "Error reading items: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if idx < 0 || idx >= len(items) {
			http.Error(w, "Index out of range", http.StatusNotFound)
			return
		}
		// Remove item
		items = append(items[:idx], items[idx+1:]...)
		if err := writeItems(items); err != nil {
			http.Error(w, "Error writing items: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return

	case http.MethodPut:
		id := r.URL.Query().Get("id")
		idx, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		var updatedItems Item
		if err := json.NewDecoder(r.Body).Decode(&updatedItems); err != nil {
			http.Error(w, "Error decoding request body: "+err.Error(), http.StatusBadRequest)
			return
		}
		items, err := readItems()
		if err != nil {
			http.Error(w, "Error reading items: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if idx < 0 || idx >= len(items) {
			http.Error(w, "Index out of range", http.StatusNotFound)
			return
		}
		items[idx] = updatedItems
		if err := writeItems(items); err != nil {
			http.Error(w, "Error writing items: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Item updated successfully",
			"item":    updatedItems,
		})
		return

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/submit", formHandler)
	http.HandleFunc("/items", itemHandler)

	fmt.Println("Server started at http://localhost:3000...")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
