.PHONY: all
all:
	go build

.PHONY: test
test: all
	go test

.PHONY: race
race:
	go test -race

.PHONY: bench
bench:
	go test -run='^$$' -bench=. -benchmem

.PHONY: lint
lint:
	golangci-lint run
