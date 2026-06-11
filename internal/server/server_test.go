package server

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/kumarmapanip/kmss-github-search/internal/github"
	githubsearchv1 "github.com/kumarmapanip/kmss-github-search/proto/githubsearchv1"
)

type mockSearcher struct {
	res     []github.SearchResultItem
	err     error
	gotTerm string
	gotUser string
}

func (m *mockSearcher) SearchCode(ctx context.Context, term, user string) ([]github.SearchResultItem, error) {
	m.gotTerm = term
	m.gotUser = user
	return m.res, m.err
}

func TestSearchEmptyTerm(t *testing.T) {
	srv := NewGithubSearchServer(&mockSearcher{}, zap.NewNop())

	_, err := srv.Search(context.Background(), &githubsearchv1.SearchRequest{SearchTerm: ""})

	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
}

func TestSearchPassesUserThrough(t *testing.T) {
	mock := &mockSearcher{
		res: []github.SearchResultItem{{HTMLURL: "https://github.com/redis/go-redis/blob/master/redis.go"}},
	}
	srv := NewGithubSearchServer(mock, zap.NewNop())

	resp, err := srv.Search(context.Background(), &githubsearchv1.SearchRequest{SearchTerm: "NewClient", User: "redis"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if mock.gotTerm != "NewClient" || mock.gotUser != "redis" {
		t.Errorf("searcher got term=%q user=%q", mock.gotTerm, mock.gotUser)
	}
	if len(resp.Results) != 1 || resp.Results[0].FileUrl != "https://github.com/redis/go-redis/blob/master/redis.go" {
		t.Errorf("unexpected results: %+v", resp.Results)
	}
}

func TestSearchInternalError(t *testing.T) {
	srv := NewGithubSearchServer(&mockSearcher{err: errors.New("boom")}, zap.NewNop())

	_, err := srv.Search(context.Background(), &githubsearchv1.SearchRequest{SearchTerm: "test"})

	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Internal {
		t.Fatalf("expected Internal error, got %v", err)
	}
}