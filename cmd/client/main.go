package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	githubsearchv1 "github.com/kumarmapanip/kmss-github-search/proto/githubsearchv1"
)

// A light weight CLI for manually testing the GithubSearchService over gRPC
func main() {
	query := flag.String("q", "", "search term")
	user := flag.String("user", "", "optional github user to filter results by")
	addr := flag.String("addr", "localhost:8080", "server address")
	flag.Parse()

	if *query == "" {
		log.Fatal("must provide a search term using -q")
	}

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := githubsearchv1.NewGithubSearchServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := client.Search(ctx, &githubsearchv1.SearchRequest{SearchTerm: *query, User: *user})
	if err != nil {
		log.Fatalf("could not search: %v", err)
	}

	fmt.Printf("Found %d results:\n", len(resp.Results))
	for i, r := range resp.Results {
		fmt.Printf("%d: [%s] %s\n", i+1, r.Repo, r.FileUrl)
	}
}
