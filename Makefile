.PHONY: build run fmt lint test clean

build:
	go build -buildvcs=false -ldflags="-s -w" -o hexloader .

run: build
	./hexloader

fmt:
	gofmt -w .

lint:
	go vet ./...

test:
	go test ./...

clean:
	rm -f hexloader
	rm -rf dist/ hexloader.AppDir/ pkg/