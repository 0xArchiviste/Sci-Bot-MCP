.PHONY: build install doctor test test-live-readonly test-live-ask fmt vet ci

build:
	mkdir -p bin
	go build -o bin/sci-bot-mcp ./cmd/sci-bot-mcp

install:
	go install ./cmd/sci-bot-mcp

doctor: build
	./bin/sci-bot-mcp doctor

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./... -count=1

test-live-readonly:
	go test ./internal/mcptools -run TestIntegrationReadOnlyAPIs -count=1 -v -timeout 5m

test-live-ask:
	SCIBOT_LIVE_ASK=1 go test ./internal/mcptools -run 'TestIntegration(AskAsync|SyncAsk)' -count=1 -v -timeout 20m

ci: vet test build
