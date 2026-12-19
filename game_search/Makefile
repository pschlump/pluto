all: build test vet

build:
	go build ./...

test:
	go test -race -count=1 .

vet:
	go vet .

bench:
	go test -run '^$$' -bench . -benchmem

.PHONY: all build test vet bench
