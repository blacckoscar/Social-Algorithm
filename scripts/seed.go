//go:build ignore

// Seed creates demo users and posts for local testing.
// Run: go run scripts/seed.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"bytes"
	"encoding/json"
)

func main() {
	base := "http://localhost:8080"
	// Register user
	reg := map[string]string{"handle": "alice", "email": "alice@test.com", "password": "secret"}
	b, _ := json.Marshal(reg)
	resp, err := http.Post(base+"/api/register", "application/json", bytes.NewReader(b))
	if err != nil {
		log.Fatalf("register: %v", err)
	}
	defer resp.Body.Close()
	var regOut struct {
		Token string `json:"token"`
	}
	json.NewDecoder(resp.Body).Decode(&regOut)
	token := regOut.Token
	if token == "" {
		log.Println("register response (may already exist):", resp.Status)
		// Try login
		login := map[string]string{"handle": "alice", "password": "secret"}
		b, _ = json.Marshal(login)
		resp2, _ := http.Post(base+"/api/login", "application/json", bytes.NewReader(b))
		defer resp2.Body.Close()
		json.NewDecoder(resp2.Body).Decode(&regOut)
		token = regOut.Token
	}
	if token == "" {
		log.Fatal("no token")
	}
	// Create posts
	posts := []map[string]interface{}{
		{"kind": "video", "caption": "First clip", "media_url": "https://example.com/1.mp4", "duration_sec": 30},
		{"kind": "image", "caption": "Photo", "media_url": "https://example.com/2.jpg"},
		{"kind": "video", "caption": "Another one", "media_url": "https://example.com/3.mp4", "duration_sec": 15},
	}
	client := &http.Client{}
	for i, p := range posts {
		b, _ := json.Marshal(p)
		req, _ := http.NewRequest("POST", base+"/api/posts", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("post %d: %v", i, err)
			continue
		}
		resp.Body.Close()
		fmt.Printf("Created post %d: %s\n", i+1, resp.Status)
	}
	fmt.Println("Seed done. GET /api/feed to see the feed.")
}
