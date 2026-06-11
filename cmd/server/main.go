package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/kumarmapanip/kmss-github-search/internal/github"
	"github.com/kumarmapanip/kmss-github-search/internal/server"
	githubsearchv1 "github.com/kumarmapanip/kmss-github-search/proto/githubsearchv1"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic("failed to build logger: " + err.Error())
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		logger.Fatal("GITHUB_TOKEN is not set")
	}

	ghClient := github.NewClient(token)
	srv := server.NewGithubSearchServer(ghClient, logger)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(server.LoggingUnaryInterceptor(logger)),
	)
	githubsearchv1.RegisterGithubSearchServiceServer(grpcServer, srv)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		logger.Fatal("failed to listen", zap.Error(err))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting grpc server", zap.String("port", port))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("server crashed", zap.Error(err))
		}
	}()

	// wait for kill signal
	<-ctx.Done()
	logger.Info("shutting down gracefully...")
	grpcServer.GracefulStop()
	logger.Info("server stopped")
}
