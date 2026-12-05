.PHONY: all test race bench
all:
	go build
test: all
	go test
race:
	go test -race
bench:
	go test -run='^$$' -bench=. -benchmem
