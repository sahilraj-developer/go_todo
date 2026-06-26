Project layout adjusted to a minimal runnable Go HTTP server.

Run locally:

```bash
go mod tidy
go build ./...
./3.exe   # on Windows, or run `go run .`
```

Server listens on `:8080` and exposes a root health endpoint `/`.
