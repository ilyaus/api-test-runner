.PHONY: build test vet fmt

build:
	CGO_ENABLED=0 go build -o bin/api-test-runner ./cmd/runner
	CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/lambda

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .
