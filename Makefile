.PHONY: test test-integration build vet lint

build:
	go build ./...

vet:
	go vet ./...

test:
	go test ./... -count=1 -race -timeout 60s

test-integration:
	go test -tags=integration ./... -count=1 -v -timeout 300s

test-all: test test-integration

lint:
	golangci-lint run ./...
