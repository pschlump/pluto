.PHONY: all build test bench vet clean

all: build test

build:
	go build

test:
	go test -v

bench:
	go test -run '^$$' -bench . -benchmem

vet:
	go vet ./...

clean:
	go clean
