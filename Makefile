.PHONY: test build cli web clean

test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

build: cli web

cli:
	go build -o bin/ttt-cli ./cmd/cli

web:
	go build -o bin/ttt-web ./cmd/web

clean:
	rm -rf bin/
	rm -f coverage.out

lint:
	go vet ./...
	go fmt ./...
