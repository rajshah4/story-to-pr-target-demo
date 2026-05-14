.PHONY: fmt lint vet test run e2e

export GOCACHE ?= $(CURDIR)/.cache/go-build

fmt:
	gofmt -w ./cmd ./internal

lint:
	test -z "$$(gofmt -l ./cmd ./internal)"

vet:
	go vet ./...

test:
	go test ./...

run:
	go run ./cmd/server

e2e:
	./scripts/sam_sandbox_e2e.sh
