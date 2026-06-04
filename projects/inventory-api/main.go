package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Item struct {
	ID        int       `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Quantity  int       `json:"quantity"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Inventory struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Item
}

func NewInventory() *Inventory {
	return &Inventory{
		nextID: 1,
		items:  make(map[int]Item),
	}
}

func (inv *Inventory) List(category string, minQty int, limit, offset int) []Item {
	inv.mu.RLock()
	defer inv.mu.RUnlock()

	result := make([]Item, 0, len(inv.items))
	for _, item := range inv.items {
		if category != "" && !strings.EqualFold(item.Category, category) {
			continue
		}
		if minQty > 0 && item.Quantity < minQty {
			continue
		}
		result = append(result, item)
	}

	if offset > len(result) {
		return []Item{}
	}
	end := len(result)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	return result[offset:end]
}

func (inv *Inventory) Summary() map[string]any {
	inv.mu.RLock()
	defer inv.mu.RUnlock()

	totalQuantity := 0
	totalValue := 0.0
	byCategory := make(map[string]int)

	for _, item := range inv.items {
		totalQuantity += item.Quantity
		totalValue += float64(item.Quantity) * item.Price
		byCategory[item.Category]++
	}

	return map[string]any{
		"items":          len(inv.items),
		"total_quantity":  totalQuantity,
		"total_value":     totalValue,
		"by_category":     byCategory,
		"average_price":   averagePrice(inv.items),
		"low_stock_items":  lowStockCount(inv.items),
		"categories_count": len(byCategory),
	}
}

func averagePrice(items map[int]Item) float64 {
	if len(items) == 0 {
		return 0
	}

	sum := 0.0
	for _, item := range items {
		sum += item.Price
	}
	return sum / float64(len(items))
}

func lowStockCount(items map[int]Item) int {
	count := 0
	for _, item := range items {
		if item.Quantity <= 5 {
			count++
		}
	}
	return count
}

func (inv *Inventory) Create(item Item) Item {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	now := time.Now().UTC()
	item.ID = inv.nextID
	item.CreatedAt = now
	item.UpdatedAt = now
	inv.items[item.ID] = item
	inv.nextID++
	return item
}

func (inv *Inventory) Get(id int) (Item, bool) {
	inv.mu.RLock()
	defer inv.mu.RUnlock()

	item, ok := inv.items[id]
	return item, ok
}

func (inv *Inventory) Update(id int, input Item) (Item, bool) {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	item, ok := inv.items[id]
	if !ok {
		return Item{}, false
	}

	item.SKU = input.SKU
	item.Name = input.Name
	item.Category = input.Category
	item.Quantity = input.Quantity
	item.Price = input.Price
	item.UpdatedAt = time.Now().UTC()
	inv.items[id] = item
	return item, true
}

func (inv *Inventory) Delete(id int) bool {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	if _, ok := inv.items[id]; !ok {
		return false
	}
	delete(inv.items, id)
	return true
}

type payload struct {
	SKU      string  `json:"sku"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func main() {
	inv := NewInventory()
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listItems(w, r, inv)
		case http.MethodPost:
			createItem(w, r, inv)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r.URL.Path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			item, ok := inv.Get(id)
			if !ok {
				http.Error(w, "item not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, item)
		case http.MethodPut:
			updateItem(w, r, inv, id)
		case http.MethodDelete:
			if !inv.Delete(id) {
				http.Error(w, "item not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/summary", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, inv.Summary())
	})

	log.Println("inventory api listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}

func listItems(w http.ResponseWriter, r *http.Request, inv *Inventory) {
	category := r.URL.Query().Get("category")
	minQty, _ := strconv.Atoi(r.URL.Query().Get("min_qty"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	writeJSON(w, http.StatusOK, map[string]any{
		"data": inv.List(category, minQty, limit, offset),
	})
}

func createItem(w http.ResponseWriter, r *http.Request, inv *Inventory) {
	item, err := decodePayload(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateItem(item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, inv.Create(item))
}

func updateItem(w http.ResponseWriter, r *http.Request, inv *Inventory, id int) {
	item, err := decodePayload(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateItem(item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	updated, ok := inv.Update(id, item)
	if !ok {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func decodePayload(r *http.Request) (Item, error) {
	defer r.Body.Close()
	var p payload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		return Item{}, err
	}

	return Item{
		SKU:      strings.TrimSpace(p.SKU),
		Name:     strings.TrimSpace(p.Name),
		Category: strings.TrimSpace(p.Category),
		Quantity: p.Quantity,
		Price:    p.Price,
	}, nil
}

func validateItem(item Item) error {
	if item.SKU == "" {
		return errors.New("sku is required")
	}
	if item.Name == "" {
		return errors.New("name is required")
	}
	if item.Category == "" {
		return errors.New("category is required")
	}
	if item.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}
	if item.Price < 0 {
		return errors.New("price cannot be negative")
	}
	return nil
}

func parseID(path string) (int, error) {
	idPart := strings.TrimPrefix(path, "/items/")
	if idPart == "" || strings.Contains(idPart, "/") {
		return 0, errors.New("invalid item id")
	}
	id, err := strconv.Atoi(idPart)
	if err != nil {
		return 0, errors.New("invalid item id")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

