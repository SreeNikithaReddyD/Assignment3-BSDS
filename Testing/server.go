package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
)

// Use a sync.Map for concurrent-safe storage.
var dataStore sync.Map
var idCounter int32
var keyList []int32 // To store keys for random GETs
var keyMutex sync.RWMutex

type Item struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		var item Item
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Use atomic operation for thread-safe ID generation.
		newID := atomic.AddInt32(&idCounter, 1)
		item.ID = newID
		dataStore.Store(item.ID, item)

		// Add the new key to our list for GETs
		keyMutex.Lock()
		keyList = append(keyList, newID)
		keyMutex.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(item)

	case "GET":
		keyMutex.RLock()
		if len(keyList) == 0 {
			keyMutex.RUnlock()
			http.Error(w, "No items available", http.StatusNotFound)
			return
		}
		// Get a random key from the list.
		randomKey := keyList[rand.Intn(len(keyList))]
		keyMutex.RUnlock()

		if value, ok := dataStore.Load(randomKey); ok {
			json.NewEncoder(w).Encode(value)
		} else {
			http.Error(w, "Item not found", http.StatusNotFound)
		}

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/items", itemsHandler)
	fmt.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}