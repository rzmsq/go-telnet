.PHONY: build lint test clean run

build:
	go build -o bin/go-telnet cmd/main.go

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

run: build
	./bin/go-telnet

all: lint build
