package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ShortLink struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Clicks    int       `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

type Store struct {
	mu    sync.RWMutex
	links map[string]ShortLink
}

func NewStore() *Store {
	return &Store{links: make(map[string]ShortLink)}
}

func (s *Store) Create(url, code string, ttl time.Duration) (ShortLink, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if code == "" {
		code = s.generateCode()
	}
	if _, exists := s.links[code]; exists {
		return ShortLink{}, errors.New("code already exists")
	}

	now := time.Now().UTC()
	link := ShortLink{
		Code:      code,
		URL:       url,
		CreatedAt: now,
	}
	if ttl > 0 {
		link.ExpiresAt = now.Add(ttl)
	}

	s.links[code] = link
	return link, nil
}

func (s *Store) Get(code string) (ShortLink, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.links[code]
	if !ok {
		return ShortLink{}, false
	}
	if !link.ExpiresAt.IsZero() && time.Now().UTC().After(link.ExpiresAt) {
		return ShortLink{}, false
	}
	return link, true
}

func (s *Store) Hit(code string) (ShortLink, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	link, ok := s.links[code]
	if !ok {
		return ShortLink{}, false
	}
	if !link.ExpiresAt.IsZero() && time.Now().UTC().After(link.ExpiresAt) {
		delete(s.links, code)
		return ShortLink{}, false
	}

	link.Clicks++
	s.links[code] = link
	return link, true
}

func (s *Store) Delete(code string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.links[code]; !ok {
		return false
	}

	delete(s.links, code)
	return true
}

func (s *Store) Stats() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()

	totalClicks := 0
	active := 0
	for _, link := range s.links {
		if link.ExpiresAt.IsZero() || time.Now().UTC().Before(link.ExpiresAt) {
			active++
		}
		totalClicks += link.Clicks
	}

	return map[string]any{
		"links":       len(s.links),
		"active":      active,
		"total_clicks": totalClicks,
	}
}

func (s *Store) generateCode() string {
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

type createRequest struct {
	URL      string `json:"url"`
	Code     string `json:"code"`
	TTLHours int    `json:"ttl_hours"`
}

func main() {
	store := NewStore()
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/links", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req createRequest
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.URL) == "" {
			http.Error(w, "url is required", http.StatusBadRequest)
			return
		}

		link, err := store.Create(req.URL, strings.TrimSpace(req.Code), time.Duration(req.TTLHours)*time.Hour)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}

		writeJSON(w, http.StatusCreated, link)
	})

	mux.HandleFunc("/api/links/", func(w http.ResponseWriter, r *http.Request) {
		code := strings.TrimPrefix(r.URL.Path, "/api/links/")
		if code == "" {
			http.Error(w, "code is required", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			link, ok := store.Get(code)
			if !ok {
				http.Error(w, "link not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, link)
		case http.MethodDelete:
			if !store.Delete(code) {
				http.Error(w, "link not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/r/", func(w http.ResponseWriter, r *http.Request) {
		code := strings.TrimPrefix(r.URL.Path, "/r/")
		if code == "" {
			http.Error(w, "code is required", http.StatusBadRequest)
			return
		}

		link, ok := store.Hit(code)
		if !ok {
			http.Error(w, "link not found", http.StatusNotFound)
			return
		}
		http.Redirect(w, r, link.URL, http.StatusFound)
	})

	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, store.Stats())
	})

	log.Println("url shortener listening on :8090")
	log.Fatal(http.ListenAndServe(":8090", mux))
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
