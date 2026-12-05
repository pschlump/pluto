.PHONY: all test bench
all:
	go build
test: all
	go test
bench:
	go test -run='^$$' -bench=. -benchmem
