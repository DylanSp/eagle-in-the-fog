.PHONY: build-frontend test-frontend test-webassets clean-frontend

GHQ_BUILD_FLAGS += -tags=webassets
bin/ghq: build-frontend
test: test-frontend test-webassets
clean: clean-frontend

build-frontend:
	npm --prefix frontend run build

test-frontend:
	npm --prefix frontend run typecheck
	npm --prefix frontend test

test-webassets: build-frontend
	go test -tags=webassets ./cmd/ghq ./internal/ghq/web

clean-frontend:
	rm -rf internal/ghq/web/dist
