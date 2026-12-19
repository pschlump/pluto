.PHONY: all build test race test-verbose cover vet fmt benchmark

all: build test vet

build:
	go build .

test:
	go test -count=1 .

race:
	go test -race -count=1 .

test-verbose:
	go test -count=1 -v .

cover:
	go test -count=1 -cover .

vet:
	go vet .

fmt:
	gofmt -w *.go

benchmark:
	go test -bench . -benchmem -run '^$$'
