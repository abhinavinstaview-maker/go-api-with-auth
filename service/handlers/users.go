package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type UserStore struct {
	mu      sync.RWMutex
	users   map[int]User
	counter int
}

func NewUserStore() *UserStore {

	store := &UserStore{
		users: make(map[int]User),
	}

	store.counter = 1
	store.users[1] = User{
		ID:   1,
		Name: "Alice",
	}

	return store
}

type Handler struct {
	store *UserStore
}

func NewHandler(store *UserStore) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	path := strings.TrimRight(r.URL.Path, "/")

	if path == "/users" {

		switch r.Method {

		case http.MethodGet:
			h.getUsers(w)

		case http.MethodPost:
			h.createUser(w, r)

		default:
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}

		return
	}

	if strings.HasPrefix(path, "/users/") {

		idStr := strings.TrimPrefix(path, "/users/")
		id, err := strconv.Atoi(idStr)

		if err != nil {
			http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
			return
		}

		switch r.Method {

		case http.MethodGet:
			h.getUserByID(w, id)

		case http.MethodDelete:
			h.deleteUser(w, id)

		default:
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		}

		return
	}

	http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
}

func (h *Handler) getUsers(w http.ResponseWriter) {

	h.store.mu.RLock()
	defer h.store.mu.RUnlock()

	users := []User{}

	for _, u := range h.store.users {
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {

	var input struct {
		Name string `json:"name"`
	}

	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil || input.Name == "" {
		http.Error(w, `{"error":"name required"}`, http.StatusBadRequest)
		return
	}

	h.store.mu.Lock()
	defer h.store.mu.Unlock()

	h.store.counter++

	user := User{
		ID:   h.store.counter,
		Name: input.Name,
	}

	h.store.users[user.ID] = user

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) getUserByID(w http.ResponseWriter, id int) {

	h.store.mu.RLock()
	defer h.store.mu.RUnlock()

	user, ok := h.store.users[id]

	if !ok {
		http.Error(w, fmt.Sprintf(`{"error":"user %d not found"}`, id), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(user)
}

func (h *Handler) deleteUser(w http.ResponseWriter, id int) {

	h.store.mu.Lock()
	defer h.store.mu.Unlock()

	if _, ok := h.store.users[id]; !ok {
		http.Error(w, fmt.Sprintf(`{"error":"user %d not found"}`, id), http.StatusNotFound)
		return
	}

	delete(h.store.users, id)

	w.WriteHeader(http.StatusNoContent)
}
