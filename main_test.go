package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleGists_Success(t *testing.T) {
	mockGists := []Gist{
		{
			ID:          "abc123",
			Description: "Test gist",
			Public:      true,
			HTMLURL:     "https://gist.github.com/octocat/abc123",
			Files: map[string]GistFile{
				"hello.rb": {Filename: "hello.rb", Type: "application/x-ruby", Language: "Ruby", Size: 167},
			},
		},
	}

	mockGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/octocat/gists" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockGists)
	}))
	defer mockGitHub.Close()

	srv := NewServer(mockGitHub.URL)

	req := httptest.NewRequest(http.MethodGet, "/octocat", nil)
	w := httptest.NewRecorder()
	srv.routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var result []Gist
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 gist, got %d", len(result))
	}
	if result[0].ID != "abc123" {
		t.Errorf("expected gist ID abc123, got %s", result[0].ID)
	}
	if result[0].Description != "Test gist" {
		t.Errorf("unexpected description: %s", result[0].Description)
	}
}

func TestHandleGists_UserNotFound(t *testing.T) {
	mockGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer mockGitHub.Close()

	srv := NewServer(mockGitHub.URL)

	req := httptest.NewRequest(http.MethodGet, "/nonexistentuser99999", nil)
	w := httptest.NewRecorder()
	srv.routes().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestHandleGists_GitHubError(t *testing.T) {
	mockGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer mockGitHub.Close()

	srv := NewServer(mockGitHub.URL)

	req := httptest.NewRequest(http.MethodGet, "/someuser", nil)
	w := httptest.NewRecorder()
	srv.routes().ServeHTTP(w, req)

	if w.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", w.Code)
	}
}

func TestHandleGists_Pagination(t *testing.T) {
	mockGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		perPage := r.URL.Query().Get("per_page")
		if page != "2" || perPage != "10" {
			http.Error(w, "unexpected pagination params", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]Gist{})
	}))
	defer mockGitHub.Close()

	srv := NewServer(mockGitHub.URL)

	req := httptest.NewRequest(http.MethodGet, "/octocat?page=2&per_page=10", nil)
	w := httptest.NewRecorder()
	srv.routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	srv := NewServer("https://api.github.com")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	srv.routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestHandleGists_GitHubAuthHeader(t *testing.T) {
	authHeaderReceived := ""
	mockGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeaderReceived = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]Gist{})
	}))
	defer mockGitHub.Close()

	srv := NewServer(mockGitHub.URL)
	srv.githubToken = "test-token"

	req := httptest.NewRequest(http.MethodGet, "/octocat", nil)
	w := httptest.NewRecorder()
	srv.routes().ServeHTTP(w, req)

	if authHeaderReceived != "Bearer test-token" {
		t.Errorf("expected auth header 'Bearer test-token', got %q", authHeaderReceived)
	}
}
