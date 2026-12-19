# copied from ../project.mk
include ../project.mk

# This file is (C) 2017-2026 Philip Schlump
# It is Licensed under BSD 3 Clause Licensed.
# See LICENSE for details.

build:
	go build

test:
	go test

bench:
	go test -bench=. -benchmem

all: build test vet bench

lint:
	gofmt -w *.go
	goimports -w *.go
	golint .

vet:
	go vet
