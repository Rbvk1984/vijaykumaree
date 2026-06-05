package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Gist struct {
	ID          string            `json:"id"`
	Description string            `json:"description"`
	Public      bool              `json:"public"`
	HTMLURL     string            `json:"html_url"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Files       map[string]GistFile `json:"files"`
}

type GistFile struct {
	Filename string `json:"filename"`
	Type     string `json:"type"`
	Language string `json:"language"`
	Size     int    `json:"size"`
}

type Server struct {
	githubBaseURL string
	httpClient    *http.Client
	githubToken   string
}

func NewServer(githubBaseURL string) *Server {
	return &Server{
		githubBaseURL: githubBaseURL,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
		githubToken:   os.Getenv("GITHUB_TOKEN"),
	}
}

func (s *Server) handleGists(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("user")
	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	page := r.URL.Query().Get("page")
	perPage := r.URL.Query().Get("per_page")
	if page == "" {
		page = "1"
	}
	if perPage == "" {
		perPage = "30"
	}

	url := fmt.Sprintf("%s/users/%s/gists?page=%s&per_page=%s", s.githubBaseURL, username, page, perPage)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, "failed to create request", http.StatusInternalServerError)
		return
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if s.githubToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.githubToken)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		http.Error(w, "failed to fetch gists from GitHub", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "failed to read response", http.StatusInternalServerError)
		return
	}

	if resp.StatusCode == http.StatusNotFound {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	if resp.StatusCode != http.StatusOK {
		http.Error(w, fmt.Sprintf("GitHub API error: %d", resp.StatusCode), http.StatusBadGateway)
		return
	}

	var gists []Gist
	if err := json.Unmarshal(body, &gists); err != nil {
		http.Error(w, "failed to parse gists", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(gists)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{user}", s.handleGists)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := NewServer("https://api.github.com")
	log.Printf("Starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, srv.routes()); err != nil {
		log.Fatal(err)
	}
}
