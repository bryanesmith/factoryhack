# Contributing

1. Open an issue first to discuss the change.
2. Keep pull requests small, one change per PR.
3. Run the tests before you push:

```sh
gofmt -l .
go vet ./...
go test -race ./...
```
