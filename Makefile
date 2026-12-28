.DEFAULT_GOAL := build

GHQ_BUILD_FLAGS :=
GO_BINARIES := bin/launcher bin/adjudicator bin/commander bin/ghq bin/calc

.PHONY: build test clean build-go test-go clean-go race FORCE
build: build-go
test: test-go
clean: clean-go

build-go: $(GO_BINARIES)

$(filter-out bin/ghq,$(GO_BINARIES)): bin/%: FORCE
	go build -trimpath -o $@ ./cmd/$*

bin/ghq: FORCE
	go build -trimpath $(GHQ_BUILD_FLAGS) -o $@ ./cmd/ghq

test-go:
	go test ./...

race:
	go test -race ./...

clean-go:
	rm -f $(GO_BINARIES)

FORCE:

# Add frontend prerequisites and GHQ flags after the native targets are defined.
-include frontend/tasks.mk
