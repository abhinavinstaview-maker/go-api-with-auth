package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type AuthStore struct {
	mu            sync.RWMutex
	tokens        map[string]time.Time
	refreshTokens map[string]time.Time
}

func NewAuthStore() *AuthStore {
	return &AuthStore{
		tokens:        make(map[string]time.Time),
		refreshTokens: make(map[string]time.Time),
	}
}

const (
	adminUser = "admin"
	adminPass = "password"
)

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *AuthStore) Login(w http.ResponseWriter, r *http.Request) {

	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	json.NewDecoder(r.Body).Decode(&input)

	if input.Username != adminUser || input.Password != adminPass {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	accessToken := generateToken()
	refreshToken := generateToken()

	accessExpiry := time.Now().Add(10 * time.Minute)
	refreshExpiry := time.Now().Add(1 * time.Hour)

	a.mu.Lock()
	a.tokens[accessToken] = accessExpiry
	a.refreshTokens[refreshToken] = refreshExpiry
	a.mu.Unlock()

	resp := map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}

	json.NewEncoder(w).Encode(resp)
}

func (a *AuthStore) ValidateToken(token string) bool {

	a.mu.RLock()
	expiry, ok := a.tokens[token]
	a.mu.RUnlock()

	if !ok {
		return false
	}

	if time.Now().After(expiry) {
		a.mu.Lock()
		delete(a.tokens, token)
		a.mu.Unlock()
		return false
	}

	return true
}

func (a *AuthStore) Refresh(w http.ResponseWriter, r *http.Request) {

	var input struct {
		RefreshToken string `json:"refresh_token"`
	}

	json.NewDecoder(r.Body).Decode(&input)

	a.mu.RLock()
	expiry, ok := a.refreshTokens[input.RefreshToken]
	a.mu.RUnlock()

	if !ok || time.Now().After(expiry) {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	newAccessToken := generateToken()
	newExpiry := time.Now().Add(10 * time.Minute)

	a.mu.Lock()
	a.tokens[newAccessToken] = newExpiry
	a.mu.Unlock()

	resp := map[string]string{
		"access_token": newAccessToken,
	}

	json.NewEncoder(w).Encode(resp)
}
