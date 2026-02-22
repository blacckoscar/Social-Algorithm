package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"feedalgo/internal/auth"
	"feedalgo/internal/config"
	"feedalgo/internal/feed"
	"feedalgo/internal/models"
	"feedalgo/internal/store"
)

type Handlers struct {
	Store    *store.Store
	Feed     *feed.Service
	Auth     *authHandler
	JWTSecret string
}

type authHandler struct {
	store *store.Store
	secret string
}

func NewHandlers(cfg *config.Config, st *store.Store, feedSvc *feed.Service) *Handlers {
	return &Handlers{
		Store:     st,
		Feed:      feedSvc,
		Auth:      &authHandler{store: st, secret: cfg.JWTSecret},
		JWTSecret: cfg.JWTSecret,
	}
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Handle   string `json:"handle"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Handle == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "handle, email, password required", http.StatusBadRequest)
		return
	}
	hash, err := store.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	u, err := h.Store.CreateUser(req.Handle, req.Email, hash)
	if err != nil {
		if err == store.ErrUserExists {
			http.Error(w, "user already exists", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tok, _ := auth.IssueToken(u.ID, u.Handle, h.JWTSecret, 7*24*time.Hour)
	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"user":  u,
		"token": tok,
	})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Handle   string `json:"handle"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	u, hash, err := h.Store.UserByHandle(req.Handle)
	if err != nil || !store.CheckPassword(hash, req.Password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	tok, _ := auth.IssueToken(u.ID, u.Handle, h.JWTSecret, 7*24*time.Hour)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user":  u,
		"token": tok,
	})
}

func (h *Handlers) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	claims := mustClaims(r)
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		Kind        string `json:"kind"`
		Caption     string `json:"caption"`
		MediaURL    string `json:"media_url"`
		DurationSec int    `json:"duration_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Kind == "" {
		req.Kind = "image"
	}
	post, err := h.Store.CreatePost(claims.UserID, req.Kind, req.Caption, req.MediaURL, req.DurationSec)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusCreated, post)
}

func (h *Handlers) GetFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 30
	}
	userID := ""
	if claims := getClaims(r); claims != nil {
		userID = claims.UserID
	}
	items, err := h.Feed.GetFeed(userID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"feed": items})
}

type contextKey string

const jwtSecretKey contextKey = "jwt_secret"

func getClaims(r *http.Request) *auth.Claims {
	secret, _ := r.Context().Value(jwtSecretKey).(string)
	if secret == "" {
		return nil
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return nil
	}
	tok := strings.TrimPrefix(authHeader, prefix)
	claims, err := auth.ParseToken(tok, secret)
	if err != nil {
		return nil
	}
	return claims
}

func mustClaims(r *http.Request) *auth.Claims {
	return getClaims(r)
}

// Middleware injects JWT secret into request context for auth.
func (h *Handlers) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), jwtSecretKey, h.JWTSecret)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func respondJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
