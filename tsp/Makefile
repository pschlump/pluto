.DEFAULT_GOAL := all

.PHONY: all build test bench vet clean

all: build test vet

build:
	go build

test:
	go test -race -count=1

bench:
	go test -run '^$$' -bench . -benchmem -count=3

vet:
	go vet

clean:
	go clean
