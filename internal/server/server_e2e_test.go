package server

import (
	"context"
	"net"
	"testing"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/kumarmapanip/kmss-github-search/internal/github"
	githubsearchv1 "github.com/kumarmapanip/kmss-github-search/proto/githubsearchv1"
)

const bufSize = 1024 * 1024

// TestEndToEndOverGRPC tests the full grpc stack in-memory
func TestEndToEndOverGRPC(t *testing.T) {
	lis := bufconn.Listen(bufSize)
	s := grpc.NewServer()

	mockClient := &mockSearcher{
		res: []github.SearchResultItem{{
			HTMLURL: "https://github.com/redis/go-redis/blob/master/options.go",
			Repository: struct {
				FullName string `json:"full_name"`
			}{FullName: "redis/go-redis"},
		}},
	}

	githubsearchv1.RegisterGithubSearchServiceServer(s, NewGithubSearchServer(mockClient, zap.NewNop()))

	go func() { _ = s.Serve(lis) }()
	defer s.Stop()

	conn, err := grpc.NewClient("passthrough://bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("Failed to dial bufnet: %v", err)
	}
	defer conn.Close()

	client := githubsearchv1.NewGithubSearchServiceClient(conn)
	resp, err := client.Search(context.Background(), &githubsearchv1.SearchRequest{SearchTerm: "test", User: "redis"})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(resp.Results) != 1 || resp.Results[0].Repo != "redis/go-redis" {
		t.Errorf("unexpected response: %v", resp.Results)
	}
}
