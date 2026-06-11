.PHONY: proto build test run-server search

proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/githubsearchv1/github_search.proto

build:
	go build -o bin/server ./cmd/server
	go build -o bin/client ./cmd/client

test:
	go test -v -race ./...

run-server:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	go run ./cmd/server

# make search Q="NewClient" U=redis
# make search Q="func main"
search:
ifndef Q
	$(error usage: make search Q="<search term>" [U=<github user>])
endif
	go run ./cmd/client -q "$(Q)" $(if $(U),-user "$(U)")