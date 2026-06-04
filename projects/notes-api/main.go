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

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NoteStore struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Note
}

func NewNoteStore() *NoteStore {
	return &NoteStore{
		nextID: 1,
		items:  make(map[int]Note),
	}
}

func (s *NoteStore) All() []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Note, 0, len(s.items))
	for _, note := range s.items {
		result = append(result, note)
	}

	return result
}

func (s *NoteStore) Create(title, content string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	note := Note{
		ID:        s.nextID,
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.items[note.ID] = note
	s.nextID++
	return note
}

func (s *NoteStore) Get(id int) (Note, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	note, ok := s.items[id]
	return note, ok
}

func (s *NoteStore) Update(id int, title, content string) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	note, ok := s.items[id]
	if !ok {
		return Note{}, false
	}

	note.Title = title
	note.Content = content
	note.UpdatedAt = time.Now().UTC()
	s.items[id] = note
	return note, true
}

func (s *NoteStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return false
	}

	delete(s.items, id)
	return true
}

type notePayload struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func main() {
	store := NewNoteStore()
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, store.All())
		case http.MethodPost:
			createNote(w, r, store)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/notes/", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r.URL.Path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			note, ok := store.Get(id)
			if !ok {
				http.Error(w, "note not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, note)
		case http.MethodPut:
			updateNote(w, r, store, id)
		case http.MethodDelete:
			if !store.Delete(id) {
				http.Error(w, "note not found", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("notes api listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func createNote(w http.ResponseWriter, r *http.Request, store *NoteStore) {
	var payload notePayload
	if err := decodeJSON(r, &payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(payload.Title) == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, store.Create(payload.Title, payload.Content))
}

func updateNote(w http.ResponseWriter, r *http.Request, store *NoteStore, id int) {
	var payload notePayload
	if err := decodeJSON(r, &payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(payload.Title) == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	note, ok := store.Update(id, payload.Title, payload.Content)
	if !ok {
		http.Error(w, "note not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func parseID(path string) (int, error) {
	idPart := strings.TrimPrefix(path, "/notes/")
	if idPart == "" || strings.Contains(idPart, "/") {
		return 0, errors.New("invalid note id")
	}

	id, err := strconv.Atoi(idPart)
	if err != nil {
		return 0, errors.New("invalid note id")
	}

	return id, nil
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

