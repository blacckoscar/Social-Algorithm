package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"feedalgo/internal/models"
	"feedalgo/internal/store"
)

// Router mounts all API routes and applies JWT middleware.
func (h *Handlers) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/register", postOnly(h.Register))
	mux.HandleFunc("/api/login", postOnly(h.Login))
	mux.HandleFunc("/api/feed", getOnly(h.GetFeed))
	mux.HandleFunc("/api/posts", h.handlePosts)
	mux.HandleFunc("/api/posts/", h.handlePostsWithID)
	return h.Middleware(mux)
}

func postOnly(fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		fn(w, r)
	}
}

func getOnly(fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		fn(w, r)
	}
}

func (h *Handlers) handlePosts(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/posts" {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		h.CreatePost(w, r)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handlers) handlePostsWithID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	path = strings.Trim(path, "/")
	parts := strings.SplitN(path, "/", 2)
	id := parts[0]
	if id == "" {
		http.NotFound(w, r)
		return
	}
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	switch {
	case action == "view" && r.Method == http.MethodPost:
		h.recordViewID(w, r, id)
	case action == "like" && r.Method == http.MethodPost:
		h.likeID(w, r, id)
	case action == "share" && r.Method == http.MethodPost:
		h.shareID(w, r, id)
	case action == "comment" && r.Method == http.MethodPost:
		h.commentID(w, r, id)
	case action == "" && r.Method == http.MethodGet:
		h.getPostID(w, r, id)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handlers) getPostID(w http.ResponseWriter, r *http.Request, id string) {
	post, err := h.Store.PostByID(id)
	if err != nil {
		if err == store.ErrPostNotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, post)
}

func (h *Handlers) recordViewID(w http.ResponseWriter, r *http.Request, id string) {
	claims := mustClaims(r)
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		WatchSec int `json:"watch_sec"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.Store.RecordEngagement(claims.UserID, id, models.EngagementView, req.WatchSec, ""); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) likeID(w http.ResponseWriter, r *http.Request, id string) {
	claims := mustClaims(r)
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.Store.RecordEngagement(claims.UserID, id, models.EngagementLike, 0, ""); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) shareID(w http.ResponseWriter, r *http.Request, id string) {
	claims := mustClaims(r)
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.Store.RecordEngagement(claims.UserID, id, models.EngagementShare, 0, ""); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) commentID(w http.ResponseWriter, r *http.Request, id string) {
	claims := mustClaims(r)
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	commentID := ""
	if req.Text != "" {
		commentID = "comment-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	if err := h.Store.RecordEngagement(claims.UserID, id, models.EngagementComment, 0, commentID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"comment_id": commentID, "status": "ok"})
}
