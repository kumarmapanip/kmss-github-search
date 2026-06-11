# kmss-github-search

A robust gRPC microservice that wraps the GitHub Code Search API.

## Requirements
* Go 1.23+
* Protocol Buffers compiler (`protoc`)
* `protoc-gen-go` and `protoc-gen-go-grpc`
* A GitHub personal access token (code search needs auth)

## Setup & Running

1. **Generate Protobufs**:
   ```bash
   make proto
   ```

2. **Set environment** — create a `.env` file or export directly:
   ```bash
   GITHUB_TOKEN=ghp_yourtoken
   PORT=8080
   ```

3. **Run the server:**
   ```bash
   set -a; . ./.env; set +a
   go run ./cmd/server
   ```

4. **Search from the CLI client** (in another terminal):
   ```bash
   go run ./cmd/client -q "NewClient" -user "redis"   # filter to a user
   go run ./cmd/client -q "func main"                 # search all of GitHub
   ```

## API

```proto
service GithubSearchService {
  rpc Search (SearchRequest) returns (SearchResponse);
}

message SearchRequest {
  string search_term = 1;
  string user = 2;        // optional, narrows results to this user's repos
}

message Result {
  string file_url = 1;
  string repo = 2;
}
```

## Tests

```bash
make test    # go test -v -race ./... 
```

the gRPC layer is tested against a mock searcher,
and an end-to-end test runs the real server + generated client over bufconn

## Notes / known limits
* Results cap at 100 (single page). Pagination is a TODO.
* GitHub allows ~10 code searches/min — the client rate-limits itself to match,
  so back-to-back searches will queue for a few seconds.
* 403/abuse responses are intentionally surfaced to the client not retried 
  to avoid API token permanently banned by GitHub.
