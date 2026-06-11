package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestSearchCodeSuccess(t *testing.T) {
	var gotAuth string
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"total_count": 1, "items": [
			{"name": "redis.go", "html_url": "https://github.com/redis/go-redis/blob/master/redis.go", "repository": {"full_name": "redis/go-redis"}}
		]}`))
	}))
	defer mockServer.Close()

	client := NewClient("dummy", WithBaseURL(mockServer.URL), WithRateLimiter(rate.Inf, 1))

	items, err := client.SearchCode(context.Background(), "test", "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotAuth != "Bearer dummy" {
		t.Errorf("expected auth header to be sent, got %q", gotAuth)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	// html_url and repository.full_name become file_url/repo in the rpc response
	if items[0].HTMLURL != "https://github.com/redis/go-redis/blob/master/redis.go" {
		t.Errorf("unexpected html_url: %q", items[0].HTMLURL)
	}
	if items[0].Repository.FullName != "redis/go-redis" {
		t.Errorf("unexpected repository: %q", items[0].Repository.FullName)
	}
}

func TestSearchCodeAPIError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message": "API rate limit exceeded"}`))
	}))
	defer mockServer.Close()

	client := NewClient("dummy", WithBaseURL(mockServer.URL), WithRateLimiter(rate.Inf, 1))

	_, err := client.SearchCode(context.Background(), "test", "")
	if err == nil {
		t.Fatal("expected an error on 403, got none")
	}
	if !strings.Contains(err.Error(), "API rate limit exceeded") {
		t.Errorf("expected github's message in the error, got %v", err)
	}
}

func TestSearchCodeUserQualifier(t *testing.T) {
	var gotQuery string
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query().Get("q")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"total_count": 0, "items": []}`))
	}))
	defer mockServer.Close()

	client := NewClient("dummy", WithBaseURL(mockServer.URL), WithRateLimiter(rate.Inf, 1))

	if _, err := client.SearchCode(context.Background(), "NewClient", "redis"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if gotQuery != "NewClient user:redis" {
		t.Errorf("expected user qualifier in query, got %q", gotQuery)
	}

	// without user the qualifier should be absent
	if _, err := client.SearchCode(context.Background(), "NewClient", ""); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if gotQuery != "NewClient" {
		t.Errorf("expected bare query, got %q", gotQuery)
	}
}

func TestSearchCodeRateLimitRespectsContext(t *testing.T) {
	// rate limit is set to 1 per hour so it is definitely blocked
	client := NewClient("dummy", WithRateLimiter(rate.Every(time.Hour), 1))
	
	// exhaust the first token immediately
	client.limiter.Allow()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := client.SearchCode(ctx, "test", "")
	if err == nil {
		t.Fatal("expected context deadline exceeded error, got none")
	}
}