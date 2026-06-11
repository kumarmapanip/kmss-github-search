package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/time/rate"
)

const (
	defaultBaseURL       = "https://api.github.com"
	defaultRatePerMinute = 10
	maxPerPage           = 100
)

type SearchResultItem struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	HTMLURL    string `json:"html_url"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
	limiter    *rate.Limiter
}

type Option func(*Client)

func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) { c.httpClient = client }
}

func WithRateLimiter(r rate.Limit, b int) Option {
	return func(c *Client) { c.limiter = rate.NewLimiter(r, b) }
}

func NewClient(token string, opts ...Option) *Client {
	// default github rate limit for code search is 10/minute
	limit := rate.Every(time.Minute / defaultRatePerMinute)
	
	c := &Client{
		token:   token,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{Timeout: 15 * time.Second},
		limiter:    rate.NewLimiter(limit, 1),
	}

	for _, opt := range opts {
		opt(c)
	}
	return c
}

// SearchCode hits the GitHub search API. If a user is provided it automatically scopes 
// the query using the "user:" qualifier.
// TODO: We're currently dropping anything past the first 100 results (GitHub'shard limit per page)
// We need to either wire up real pagination here or at least pass total_count back to the client
func (c *Client) SearchCode(ctx context.Context, term, user string) ([]SearchResultItem, error) {
	query := term
	if user != "" {
		query += " user:" + user
	}

	// queue behind rate limit
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit wait: %w", err)
	}

	reqURL := fmt.Sprintf("%s/search/code?q=%s&per_page=%d", c.baseURL, url.QueryEscape(query), maxPerPage)
	
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create req: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	// github requires a user agent or they block the request
	req.Header.Set("User-Agent", "kmss-github-search/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)

		// 403 on this endpoint
		if resp.StatusCode == http.StatusForbidden {
			// TODO: retry with backoff
			return nil, fmt.Errorf("github rate limit hit (403): %s", apiErr.Message)
		}
		return nil, fmt.Errorf("github api error: status %d: %s", resp.StatusCode, apiErr.Message)
	}

	var payload struct {
		TotalCount int                `json:"total_count"`
		Items      []SearchResultItem `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return payload.Items, nil
}