package server

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/kumarmapanip/kmss-github-search/internal/github"
	githubsearchv1 "github.com/kumarmapanip/kmss-github-search/proto/githubsearchv1"
)

type CodeSearcher interface {
	SearchCode(ctx context.Context, term, user string) ([]github.SearchResultItem, error)
}

type GithubSearchServer struct {
	githubsearchv1.UnimplementedGithubSearchServiceServer
	searcher CodeSearcher
	logger   *zap.Logger
}

func NewGithubSearchServer(searcher CodeSearcher, logger *zap.Logger) *GithubSearchServer {
	return &GithubSearchServer{
		searcher: searcher,
		logger:   logger,
	}
}

func (s *GithubSearchServer) Search(ctx context.Context, req *githubsearchv1.SearchRequest) (*githubsearchv1.SearchResponse, error) {
	if req.SearchTerm == "" {
		return nil, status.Error(codes.InvalidArgument, "search_term cannot be empty")
	}

	items, err := s.searcher.SearchCode(ctx, req.SearchTerm, req.User)
	if err != nil {
		s.logger.Error("failed to search code", zap.Error(err), zap.String("search_term", req.SearchTerm))
		return nil, status.Errorf(codes.Internal, "internal search error: %v", err)
	}

	var results []*githubsearchv1.Result
	for _, item := range items {
		results = append(results, &githubsearchv1.Result{
			FileUrl: item.HTMLURL,
			Repo:    item.Repository.FullName,
		})
	}

	return &githubsearchv1.SearchResponse{Results: results}, nil
}