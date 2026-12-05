.PHONY: all
all:
	go build

.PHONY: test
test: all
	go test

.PHONY: bench
bench:
	go test -run='^$$' -bench=. -benchmem

.PHONY: lint
lint:
	golangci-lint run
